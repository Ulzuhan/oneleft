export type Item = { appid: number; name: string; playtime_forever?: number }
// Only these three properties may leave the file picker. In particular AppState
// also contains a local installation path and a LastOwner field.
function clean(raw: unknown): Item {
  if (!raw || typeof raw !== 'object') throw Error('steamBad')
  const { appid, name, playtime_forever } = raw as Record<string, unknown>
  if (
    typeof appid !== 'number' ||
    !Number.isSafeInteger(appid) ||
    appid < 1 ||
    appid > 4294967295 ||
    typeof name !== 'string' ||
    !name.trim() ||
    name.trim().length > 240
  )
    throw Error('steamBad')
  if (
    playtime_forever !== undefined &&
    (typeof playtime_forever !== 'number' ||
      !Number.isSafeInteger(playtime_forever) ||
      playtime_forever < 0 ||
      playtime_forever > 60000000)
  )
    throw Error('steamBad')
  return { appid, name: name.trim(), playtime_forever }
}
export function parseFile(name: string, source: string): Item[] {
  const input = source.replace(/^\uFEFF/, '').trim()
  if (/\.acf$/i.test(name)) {
    if (!/^"AppState"\s*\{/i.test(input) || !input.endsWith('}')) throw Error('steamBad')
    const id = input.match(/^\s*"appid"\s*"(\d+)"/im)?.[1]
    const title = input.match(/^\s*"name"\s*"((?:[^"\\\r\n]|\\.)*)"/im)?.[1]?.replace(/\\(["\\])/g, '$1')
    const fileID = name.match(/^appmanifest_(\d+)\.acf$/i)?.[1]
    if (!id || (fileID && id !== fileID)) throw Error('steamBad')
    return [clean({ appid: Number(id), name: title })]
  }
  let data
  try {
    data = JSON.parse(input)
  } catch {
    throw Error('steamBad')
  }
  if (data?.response && !data.response.games) throw Error('steamPrivate')
  const games = Array.isArray(data) ? data : (data?.response?.games ?? data?.games)
  if (!Array.isArray(games) || !games.length || games.length > 20000) throw Error('steamBad')
  const declared = data?.response?.game_count ?? data?.game_count
  if (declared !== undefined && (!Number.isSafeInteger(declared) || declared !== games.length))
    throw Error('steamIncomplete')
  if (
    games.some((game: unknown) => game && typeof game === 'object' && 'appid' in game && !('name' in game))
  )
    throw Error('steamIncomplete')
  return games.map(clean)
}
