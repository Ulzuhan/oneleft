// Keep camera files on the device. Canvas applies the encoded orientation and
// exports only pixels. The API independently decodes, checks and re-encodes.
export async function privateImage(file: File, cover = false) {
  if (file.size > 15_000_000 || !['image/jpeg', 'image/png', 'image/webp'].includes(file.type))
    throw Error('badPhoto')
  const image = await createImageBitmap(file)
  try {
    const w = image.width,
      h = image.height
    if (!w || !h || w * h > 52_000_000) throw Error('badPhoto')
    const edge = cover ? 1080 : 1600
    const limit = Math.min(1, edge / Math.max(w, h))
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d', { alpha: false })
    if (!ctx) throw Error('badPhoto')
    for (const scale of [1, 0.78, 0.56, 0.4]) {
      canvas.width = Math.max(1, Math.round(w * limit * scale))
      canvas.height = Math.max(1, Math.round(h * limit * scale))
      ctx.imageSmoothingQuality = 'high'
      ctx.drawImage(image, 0, 0, canvas.width, canvas.height)
      const data = canvas.toDataURL('image/jpeg', 0.89)
      if (data.startsWith('data:image/jpeg;base64,') && data.length < 666600) return data
    }
    throw Error('badPhoto')
  } finally {
    image.close()
  }
}
