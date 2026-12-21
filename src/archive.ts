// Read only our small USTAR headers and individual blobs. No paths are
// extracted to disk and no complete archive is held in memory.
const dec = new TextDecoder('utf-8', { fatal: true })
function text(raw: Uint8Array, start: number, end: number) {
  return dec.decode(raw.slice(start, end)).split('\0')[0]
}
async function digest(b: Blob) {
  const bytes = await crypto.subtle.digest('SHA-256', await b.arrayBuffer())
  return [...new Uint8Array(bytes)].map((v) => v.toString(16).padStart(2, '0')).join('')
}
export async function parseArchive(file: Blob) {
  const entries = new Map<string, Blob>()
  const invalid = () => {
    throw Error('archiveBad')
  }
  if (file.size % 512 || file.size < 2048 || file.size > 5 * 1024 ** 3) invalid()
  let pos = 0,
    ended = false
  while (pos < file.size) {
    const block = new Uint8Array(await file.slice(pos, pos + 512).arrayBuffer())
    if (!block.some(Boolean)) {
      if (
        pos + 1024 !== file.size ||
        new Uint8Array(await file.slice(pos + 512).arrayBuffer()).some(Boolean)
      )
        invalid()
      ended = true
      break
    }
    const name = text(block, 0, 100)
    if (text(block, 257, 263) !== 'ustar' || block[156] !== 48 || entries.has(name) || entries.size >= 2050)
      invalid()
    const sum = parseInt(text(block, 148, 156), 8)
    block.fill(32, 148, 156)
    if (sum !== block.reduce((s, n) => s + n, 0)) invalid()
    const n = parseInt(text(block, 124, 136), 8)
    const json = name === 'library.json'
    const sha = name === 'library.sha256'
    if (!json && !sha && !/^photos\/[a-f0-9]{64}\.jpg$/.test(name)) invalid()
    pos += 512
    if (
      !Number.isSafeInteger(n) ||
      n < 1 ||
      n > (json ? 33 * 1024 ** 2 : sha ? 64 : 2 * 1024 ** 2) ||
      pos + n > file.size
    )
      invalid()
    entries.set(
      name,
      file.slice(pos, pos + n, json ? 'application/json' : sha ? 'text/plain' : 'image/jpeg'),
    )
    pos += Math.ceil(n / 512) * 512
  }
  const data = entries.get('library.json'),
    checksum = entries.get('library.sha256')
  if (!ended || !data || !checksum || (await digest(data)) !== (await checksum.text()))
    throw Error('archiveBad')
  const archive = JSON.parse(await data.text())
  if (!['oneleft/1', 'oneleft/2'].includes(archive.format) || !Array.isArray(archive.library?.games))
    invalid()
  const pictures = new Set<string>()
  for (const g of archive.library.games) {
    if (!Array.isArray(g.copies)) invalid()
    if (g.cover) pictures.add(g.cover)
    for (const c of g.copies) if (c.photo) pictures.add(c.photo)
  }
  if (pictures.size + 2 !== entries.size) invalid()
  for (const name of pictures) {
    if (!/^\/api\/v1\/photos\/[a-f0-9]{64}$/.test(name)) invalid()
    const id = name.slice(-64)
    const photo = entries.get('photos/' + id + '.jpg')
    if (!photo || (await digest(photo)) !== id) invalid()
  }
  return { archive, entries }
}
