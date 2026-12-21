import { useState } from 'react'
import { ScanBarcode, ChevronDown, PackageOpen } from 'lucide-react'
import { Field, useApp } from './context'
import type { Copy } from './library'
const options = {
  medium: ['disc', 'cartridge', 'keyCard', 'code', 'other'],
  seal: ['sealed', 'opened'],
  manual: ['yes', 'no', 'na'],
  box: ['yes', 'no', 'na'],
  access: ['owned', 'subscription'],
}
export function CollectorFields({
  copy,
  patch,
  fixedMedium,
}: {
  copy: Copy
  patch: (v: Partial<Copy>) => void
  fixedMedium?: boolean
}) {
  const { t } = useApp()
  const [error, warn] = useState(false)
  const [scanning, scan] = useState(false)
  const Detector = (
    window as unknown as {
      BarcodeDetector?: new (opts: { formats: string[] }) => {
        detect: (bmp: ImageBitmap) => Promise<{ rawValue: string }[]>
      }
    }
  ).BarcodeDetector
  async function detect(file?: File) {
    if (!file || !Detector) return
    warn(false)
    scan(true)
    try {
      if (file.size > 16 * 1024 * 1024) throw Error()
      const bmp = await createImageBitmap(file)
      try {
        const found = await new Detector({ formats: ['ean_13', 'ean_8', 'upc_a', 'upc_e'] }).detect(bmp)
        if (found.length !== 1 || !/^(?:[0-9]{8}|[0-9]{12,14})$/.test(found[0].rawValue)) throw Error()
        patch({ barcode: found[0].rawValue })
      } finally {
        bmp.close()
      }
    } catch {
      warn(true)
    } finally {
      scan(false)
    }
  }
  function option(k: keyof typeof options, label: string) {
    return (
      <Field label={t(label)}>
        <select
          disabled={fixedMedium && k === 'medium'}
          value={copy[k] || ''}
          onChange={(e) => patch({ [k]: e.target.value })}
        >
          <option value="">{t('unspecified')}</option>
          {options[k].map((opt) => (
            <option value={opt} key={opt}>
              {t('item_' + opt)}
            </option>
          ))}
        </select>
      </Field>
    )
  }
  return (
    <details className="collector">
      <summary>
        <PackageOpen />
        {t('itemDetails')}
        <ChevronDown />
      </summary>
      <div className="fields">
        <Field label={t('itemRegion')}>
          <input
            value={copy.region || ''}
            placeholder="PAL / USA / JP"
            maxLength={40}
            onChange={(e) => patch({ region: e.target.value })}
          />
        </Field>
        {copy.kind === 'digital' ? (
          option('access', 'itemAccess')
        ) : (
          <>
            <Field label={t('itemLanguage')}>
              <input
                value={copy.boxLanguage || ''}
                maxLength={60}
                placeholder="ES, EN, FR, DE"
                onChange={(e) => patch({ boxLanguage: e.target.value })}
              />
            </Field>
            {option('medium', 'itemMedium')}
            {option('seal', 'itemSeal')}
            {option('box', 'itemBox')}
            {option('manual', 'itemManual')}
            <Field label={t('itemCode')}>
              <input
                inputMode="numeric"
                pattern="[0-9]{8}|[0-9]{12,14}"
                title={t('itemDigits')}
                maxLength={14}
                placeholder="EAN / UPC"
                value={copy.barcode || ''}
                onChange={(e) => patch({ barcode: e.target.value.replace(/\D/g, '') })}
              />
            </Field>
            {Detector && (
              <label className="upload scan-code">
                <ScanBarcode />
                {t(scanning ? 'scanInProgress' : 'scanPhoto')}
                <input
                  type="file"
                  accept="image/*"
                  capture="environment"
                  disabled={scanning}
                  onChange={(e) => {
                    void detect(e.target.files?.[0])
                    e.target.value = ''
                  }}
                />
              </label>
            )}
            {error && (
              <p className="mini" role="alert">
                {t('scanManual')}
              </p>
            )}
          </>
        )}
      </div>
    </details>
  )
}
