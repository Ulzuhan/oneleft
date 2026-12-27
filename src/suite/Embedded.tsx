/** @jsxRuntime automatic */
import { useSyncExternalStore } from "react";
import { Preferences, Switcher } from "./Header";
import catalog from "../catalog.json";
import "./nav.js";

type Locale = keyof typeof catalog.langs;
export type Mode = "dark"|"light"|"system";
const current = "oneleft";
const sprite = "/kc/icons-v1.svg?v=68144469";
const media = matchMedia("(prefers-color-scheme: light)");
function subscribe(listener:()=>void) {
  media.addEventListener("change",listener);
  return ()=>media.removeEventListener("change",listener);
}
export function useResolvedTheme(mode: Mode) {
  const light=useSyncExternalStore(subscribe,()=>media.matches);
  return mode==="system" ? (light ? "light" : "dark") : mode;
}

type Options = { lang:Locale; mode: Mode };
const labels = (lang:Locale) => (key:string) => catalog.labels[lang][key as keyof typeof catalog.labels.en];

/** Only add explicit preferences to new catalogue URLs. Never forward
 * other fields from the user's current game, library or shared profile. */
export function SuiteMenu({lang,mode,home}: Options & {home:string}) {
  const text=labels(lang);
  const hints="?lang="+lang+"&kc_theme="+mode;
  const entries=catalog.services.filter(s=>s.in_switcher).map(s=>({
    slug:s.slug, name:s.name, description:text(s.slug+".desc"),
    href: s.slug===current ? home : s.url+(s.app_path || "/")+hints,
  }));
  const links={
    labs:"https://kaicorplabs.com"+(lang==="en" ? "/" : "/"+lang+"/")+"?kc_theme="+mode,
    account:"https://account.kaicorplabs.com/"+hints,
    status:catalog.services.find(s=>s.slug==="statusdrop")!.url+"/"+hints,
  };
  return <div className="kn kn-embedded" lang={lang} data-kc-version="0.3.0">
    <Switcher {...{current,sprite,text,links,entries}}/>
  </div>;
}

export function SuitePreferences({lang,mode,onLanguage,onMode}: Options & {
  onLanguage:(code:Locale)=>void; onMode:(mode:Mode)=>void;
}) {
  const text=labels(lang);
  const languages=Object.entries(catalog.langs).map(([code,name])=>({code,name,href:"/?lang="+code}));
  const choices:Mode[]=["system","light","dark"];
  return <div className="kn kn-embedded" lang={lang}>
    <div className="kn-controls">
      <Preferences language={lang} {...{languages,text,sprite}} onLanguage={code=>onLanguage(code as Locale)}
        themeOptions={choices.map(choice=><button key={choice} type="button" data-kn-mode={choice}
          aria-pressed={choice===mode} onClick={()=>onMode(choice)}>{text(choice)}</button>)} />
    </div>
  </div>;
}
