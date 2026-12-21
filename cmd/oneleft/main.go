package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Ulzuhan/oneleft/internal/brand"
	"github.com/Ulzuhan/oneleft/internal/server"
)

var version = "dev"

// An explicit file is for loopback development only. Containers get their
// settings from the deployment environment and accept only HTTPS origins.
func configuration(path string, get func(string) string) (server.Config, string, error) {
	var c server.Config
	if path != "" {
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() || st.Mode()&0077 != 0 {
			return c, "", errors.New("pass -config with a private file (0600)")
		}
		data, e := os.ReadFile(path)
		if e != nil || json.Unmarshal(data, &c) != nil {
			return c, "", errors.New("configuration unavailable")
		}
		u, e := url.Parse(c.Origin)
		if e != nil || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Scheme != "http" || u.String() != "http://"+u.Host {
			return c, "", errors.New("loopback origin required for -config")
		}
		// Keep local fixtures offline by default, even in a shell used for deployments.
		if get("ONELEFT_LOCAL_IGDB") == "1" {
			c.IGDBClient, c.IGDBSecret = get("ONELEFT_IGDB_CLIENT_ID"), get("ONELEFT_IGDB_CLIENT_SECRET")
			if c.IGDBClient == "" || c.IGDBSecret == "" {
				return c, "", errors.New("local IGDB needs both provider settings")
			}
		}
		return c, u.Host, nil
	}
	c = server.Config{
		SteamKey: get("ONELEFT_STEAM_WEB_KEY"), IGDBClient: get("ONELEFT_IGDB_CLIENT_ID"), IGDBSecret: get("ONELEFT_IGDB_CLIENT_SECRET"),
		Origin: get("ONELEFT_ORIGIN"), Account: get("ONELEFT_ACCOUNT"), Issuer: get("ONELEFT_ISSUER"),
		ClientID: get("ONELEFT_CLIENT_ID"), ClientSecret: get("ONELEFT_CLIENT_SECRET"),
		Key: get("ONELEFT_KEY"), Group: get("ONELEFT_GROUP"), DB: "/data/oneleft.db",
	}
	for _, v := range []string{c.Origin, c.Account, c.Issuer} {
		u, e := url.Parse(v)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(v, "/") || v != "https://"+u.Host+u.Path || v != c.Issuer && u.Path != "" {
			return c, "", errors.New("canonical HTTPS endpoints required")
		}
	}
	if c.ClientID == "" || c.ClientSecret == "" || c.Group == "" || len(c.Key) != 64 {
		return c, "", errors.New("missing OneLeft credentials, key or group")
	}
	return c, ":3477", nil
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		os.Stdout.WriteString(version + "\n")
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "check-igdb" {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		err := server.CheckIGDB(ctx, os.Getenv("ONELEFT_IGDB_CLIENT_ID"), os.Getenv("ONELEFT_IGDB_CLIENT_SECRET"))
		cancel()
		if err != nil {
			log.Fatal(err)
		}
		os.Stdout.WriteString("IGDB authentication, search and JPEG OK\n")
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		req, _ := http.NewRequest("GET", "http://127.0.0.1:3477/healthz", nil)
		u, e := url.Parse(os.Getenv("ONELEFT_ORIGIN"))
		if e != nil || u.Host == "" {
			os.Exit(1)
		}
		req.Host = u.Host
		client := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := client.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		resp.Body.Close()
		return
	}

	syscall.Umask(0077)
	config := flag.String("config", "", "path to the private catalogue configuration")
	assets := flag.String("assets", "public", "static assets")
	art := flag.String("verify-public-art", "", "verify old IGDB covers for one listed @alias using only its published titles")
	applyArt := flag.Bool("apply-art", false, "attach verified IGDB covers to matching public games and wishes")
	flag.Parse()
	if *applyArt && *art == "" {
		log.Fatal("-apply-art requires -verify-public-art")
	}
	c, addr, e := configuration(*config, os.Getenv)
	if e != nil {
		log.Fatal(e)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c.BuildVersion = version
	api, e := server.New(ctx, c, os.DirFS(*assets))
	if e != nil {
		log.Fatal("OneLeft could not initialise storage or configuration")
	}
	defer api.Close()
	if *art != "" {
		report, err := api.VerifyPublicArt(ctx, *art, *applyArt)
		if err != nil {
			log.Fatal("Could not verify the selected public page. No artwork was published.")
		}
		log.Printf("Eligible %d, IGDB matches %d, unresolved %d, updated cards %d", report.Eligible, report.Matched, report.Unmatched, report.Updated)
		return
	}
	srv := &http.Server{Addr: addr, Handler: api, ReadHeaderTimeout: 6 * time.Second, ReadTimeout: 35 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32768}
	go func() {
		tick := time.NewTicker(5 * time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				api.Sweep(ctx)
			}
		}
	}()
	done := make(chan error, 1)
	go func() { log.Print(brand.Name, " ", c.Origin); done <- srv.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	case e := <-done:
		if e != nil && e != http.ErrServerClosed {
			log.Fatal(e)
		}
	}
}
