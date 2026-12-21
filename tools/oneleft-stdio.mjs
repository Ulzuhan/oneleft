#!/usr/bin/env node
// Adapter for hosts that can start a local subprocess but cannot speak MCP
// over HTTP. The hosted endpoint is stateless and responds with JSON.
import { createInterface } from 'node:readline'
import { once } from 'node:events'

const service = 'https://oneleft.kaicorplabs.com/mcp'
const validVersion = (v) => typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v)
const failure = (id, code, message) => ({ jsonrpc: '2.0', id, error: { code, message } })

export async function bridge({ input, output, token, request = fetch }) {
  if (!/^kc_pat_[A-Za-z0-9_-]{43}$/.test(token)) throw new Error('Missing or invalid personal token')
  const lines = createInterface({ input, crlfDelay: Infinity, terminal: false })
  let version
  async function emit(message) {
    if (!output.write(JSON.stringify(message) + '\n')) await once(output, 'drain')
  }
  for await (const line of lines) {
    if (!line.trim()) continue
    let body
    try {
      body = JSON.parse(line)
    } catch {
      await emit(failure(null, -32700, 'Parse error'))
      continue
    }
    if (
      !body ||
      body.jsonrpc !== '2.0' ||
      typeof body.method !== 'string' ||
      !body.method ||
      ('id' in body && typeof body.id !== 'string' && !Number.isSafeInteger(body.id)) ||
      Buffer.byteLength(line) > 1024 * 1024
    ) {
      await emit(failure(null, -32600, 'Invalid Request'))
      continue
    }
    const notify = !('id' in body)
    try {
      const response = await request(service, {
        method: 'POST',
        redirect: 'error',
        signal: AbortSignal.timeout(30000),
        headers: {
          'Content-Type': 'application/json',
          Accept: 'application/json, text/event-stream',
          Authorization: 'Bearer ' + token,
          ...(version && body.method !== 'initialize' ? { 'MCP-Protocol-Version': version } : {}),
        },
        body: JSON.stringify(body),
      })
      if (notify || !response.ok) {
        await response.body?.cancel()
        if (!notify)
          await emit(
            failure(
              body.id,
              -32001,
              response.status === 401 || response.status === 403
                ? 'Renew the personal token in OneLeft.'
                : 'OneLeft returned HTTP ' + response.status,
            ),
          )
        continue
      }
      const result = await response.json()
      if (result?.jsonrpc !== '2.0' || result.id !== body.id || 'error' in result === 'result' in result)
        throw new Error()
      if (body.method === 'initialize' && validVersion(result.result?.protocolVersion))
        version = result.result.protocolVersion
      await emit(result)
    } catch {
      // Keep credentials, arbitrary response bodies and tool arguments out
      // of stderr. Never retry a possibly committed request automatically.
      if (!notify)
        await emit(failure(body.id, -32000, 'OneLeft request failed. Check the result before retrying.'))
    }
  }
}

if (import.meta.main) {
  const token = process.env.ONELEFT_TOKEN
  delete process.env.ONELEFT_TOKEN
  if (!token || !/^kc_pat_[A-Za-z0-9_-]{43}$/.test(token)) {
    console.error('Set ONELEFT_TOKEN to a personal OneLeft token in the client’s secret store.')
    process.exitCode = 1
  } else {
    try {
      await bridge({ input: process.stdin, output: process.stdout, token })
    } catch {
      console.error('OneLeft stdio transport closed.')
      process.exitCode = 1
    }
  }
}
