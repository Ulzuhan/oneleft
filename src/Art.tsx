import { useId } from 'react'
import { Award, Boxes, Disc3, Gamepad2, Gem, LibraryBig, Medal, Trophy } from 'lucide-react'
import { hardware, type System, type Badge, unlocked } from './library'

export function Hardware({ sys }: { sys: System }) {
  const id = useId().replace(/[^a-z0-9]/gi, ''),
    c = hardware(sys).a
  const fill = (s: string) => 'url(#' + id + s + ')'
  const stick = (x: number, y: number, r = 12) => (
    <g transform={`translate(${x} ${y})`}>
      <circle r={r + 2} cy="2" fill="#0007" />
      <circle r={r + 1} fill={fill('ink')} stroke="#121521" strokeWidth="2" />
      <circle r={r - 2} fill="none" stroke="#64697a" />
      <circle r={r - 4} fill="#232631" />
    </g>
  )
  const dpad = (x: number, y: number) => (
    <path
      transform={`translate(${x} ${y})`}
      d="M-14-4h10v-10h8v10h10v8H4v10h-8V4h-10Z"
      stroke="#090b18"
      strokeWidth="1.5"
      fill={fill('ink')}
    />
  )
  const keys = (x: number, y: number, step = 11, colors = false) => (
    <g>
      {[
        [0, -step],
        [step, 0],
        [0, step],
        [-step, 0],
      ].map(([dx, dy], i) => (
        <g key={i}>
          <circle cx={x + dx} cy={y + dy + 1} r={step * 0.44} fill="#070b18" />
          <circle cx={x + dx} cy={y + dy} r={step * 0.36} fill={fill('ink')} />
          <circle
            cx={x + dx}
            cy={y + dy}
            r={step * 0.15}
            fill={colors ? ['#fae069', '#ff5e61', '#67d995', '#55a1ff'][i] : '#aeb7c9'}
          />
        </g>
      ))}
    </g>
  )
  const dual = sys === 'ps5' || sys === 'ps4',
    cube = sys === 'cube'
  const controller = dual || cube || sys === 'xbox'
  return (
    <svg className={'device device-' + sys} viewBox="0 0 300 160" aria-hidden="true">
      <defs>
        {Object.entries({
          ink: ['#727b90', '#20232c', '#070911'],
          white: ['#fafaff', '#e7efff', '#9399ac'],
          l: ['#69ffff', '#02bcdb', '#047aa5'],
          r: ['#ff9576', '#ff5045', '#c71c32'],
          tone: ['#fff', c, '#121833'],
        }).map(([k, v]) => (
          <linearGradient key={k} id={id + k} x1="0" y1="0" x2=".2" y2="1">
            <stop stopColor={v[0]} />
            <stop offset=".35" stopColor={v[1]} />
            <stop offset="1" stopColor={v[2]} />
          </linearGradient>
        ))}
        <linearGradient id={id + 'shine'} x1=".1" y1="0" x2="1" y2=".5">
          <stop stopColor="#e0f8ff" stopOpacity=".44" />
          <stop offset=".64" stopColor="#bfe9ff" stopOpacity="0" />
        </linearGradient>
        <clipPath id={id + 'screen'}>
          <rect x="61" y="32" width="178" height="96" rx="3" />
        </clipPath>
      </defs>
      {sys === 'sw' && (
        <g transform="translate(0 -1) rotate(-9 150 80)">
          <rect x="7" y="23" width="286" height="121" rx="31" fill="#101621" />
          <rect
            x="43"
            y="18"
            width="214"
            height="121"
            rx="4"
            fill="#080d17"
            stroke="#515869"
            strokeWidth="2"
          />
          <g clipPath={fill('screen')}>
            <image href="/art/sol.webp" width="254" height="102" x="2" y="29" />
            <rect x="61" y="32" width="178" height="96" fill={fill('shine')} />
          </g>
          <path d="M46 18H35A29 29 0 0 0 6 47v64a29 29 0 0 0 29 29H46Z" fill={fill('l')} />
          <path d="M254 18h11a29 29 0 0 1 29 29v64a29 29 0 0 1-29 29h-11Z" fill={fill('r')} />
          {stick(26, 56, 12)}
          {keys(26, 96, 10)}
          {keys(274, 57, 10)}
          {stick(274, 96, 12)}
          <path d="M31 30h10m218 0h10m-5-5v10" stroke="#11131a" strokeWidth="3.5" />
          <rect width="8" height="8" x="32" y="116" fill="#161924" rx="1" />
          <circle cx="264" cy="120" r="5" fill="#1a2636" stroke="#a1a7ac" strokeWidth="2" />
        </g>
      )}
      {controller && (
        <g transform="rotate(-10 150 80)">
          <path
            d="M76 27C65 31 42 107 48 131C55 167 92 122 109 103H192C215 140 263 174 251 115C246 83 239 40 216 26Q193 18 174 28H119Q97 17 76 27Z"
            fill="#10121d"
            transform="translate(0,6)"
          />
          <path
            d="M76 27C65 31 42 107 48 131C55 167 92 122 109 103H192C215 140 263 174 251 115C246 83 239 40 216 26Q193 18 174 28H119Q97 17 76 27Z"
            fill={sys === 'ps5' ? fill('white') : cube ? fill('tone') : fill('ink')}
            stroke="#efefff"
            strokeOpacity=".3"
            strokeWidth="1.4"
          />
          {dual ? (
            <>
              <path
                d="M109 31H187L178 67H118Z"
                fill={fill(sys === 'ps5' ? 'white' : 'ink')}
                stroke="#659aff"
                strokeWidth="2"
              />
              <path d="M71 120Q97 82 121 83H176Q205 86 226 120L189 104H106Z" fill="#15192a" />
              {dpad(91, 58)}
              {stick(122, 91)}
              {stick(176, 91)}
            </>
          ) : (
            <>
              {stick(91, 58)}
              {dpad(122, 90)}
              {stick(177, 90)}
              <circle cx="150" cy="46" r="9" fill={c} />
            </>
          )}
          {keys(208, 58, 15, !dual)}
        </g>
      )}
      {sys === 'gba' && (
        <g transform="rotate(-10 150 80)">
          <path
            d="M27 79Q12 28 83 28Q148 8 220 28Q289 29 271 83Q255 142 212 132Q151 153 87 132Q42 139 27 79"
            fill={fill('tone')}
            stroke="#68cbcd"
            strokeWidth="3"
          />
          <rect x="82" y="26" width="136" height="106" rx="8" fill="#192136" />
          <image
            href="/art/sol.webp"
            x="94"
            y="40"
            width="112"
            height="76"
            preserveAspectRatio="xMidYMid slice"
          />
          {dpad(54, 72)}
          <circle cx="234" cy="80" r="8" fill="#22313e" />
          <circle cx="253" cy="68" r="8" fill="#22313e" />
        </g>
      )}
      {sys === '3ds' && (
        <g transform="rotate(-8 150 80)">
          <rect x="79" y="8" rx="8" width="142" height="73" fill="#171822" stroke={c} strokeWidth="4" />
          <image
            href="/art/sol.webp"
            x="99"
            y="15"
            width="102"
            height="57"
            preserveAspectRatio="xMidYMid slice"
          />
          <rect x="74" y="82" width="152" height="63" rx="9" fill={fill('tone')} />
          <rect x="109" y="85" width="82" height="54" rx="4" fill="#161d34" />
          <rect x="115" y="89" width="70" height="46" rx="3" fill="#add6ee" />
          {dpad(93, 111)}
          {keys(207, 110, 10)}
        </g>
      )}
      {sys === 'pc' && (
        <g transform="rotate(-6 150 80)">
          <path d="M142 108h16v24h29l6 6h-87l6-6h30" fill={fill('ink')} />
          <rect x="45" y="11" width="210" height="112" fill="#101221" stroke="#71798c" rx="5" />
          <image
            x="51"
            y="17"
            width="198"
            height="98"
            href="/art/sol.webp"
            preserveAspectRatio="xMidYMid slice"
          />
          <path d="M85 136H206l11 16H73Z" fill={fill('ink')} stroke={c} />
          <path d="M85 143h120m-124 5h127" stroke={c} strokeDasharray="6 3" strokeWidth="2" />
        </g>
      )}
    </svg>
  )
}
export function MedalArt({ b, big = false }: { b: Badge; big?: boolean }) {
  const Icon =
    b.type === 'set'
      ? Trophy
      : b.type === 'physical'
        ? Disc3
        : (
            { big: LibraryBig, regular: Gamepad2, played: Medal, shelf: Boxes } as Record<
              string,
              typeof Award
            >
          )[b.type] || Gem
  const c = b.sys ? hardware(b.sys).a : '#eab750'
  return (
    <span
      className={'medal' + (unlocked(b) ? ' has' : '') + (big ? ' grand' : '')}
      style={{ '--metal': c } as React.CSSProperties}
      aria-hidden="true"
    >
      <span>
        <Icon />
      </span>
    </span>
  )
}
export function DotMark() {
  return (
    <svg className="dotsign" viewBox="0 0 26 26" aria-hidden="true">
      {Array.from({ length: 9 }, (_, i) => (
        <circle
          key={i}
          cx={13 + 9 * Math.cos((i * 2 * Math.PI) / 9)}
          cy={13 + 9 * Math.sin((i * 2 * Math.PI) / 9)}
          r={2.15}
          fill="currentColor"
          opacity={0.37 + i * 0.071}
        />
      ))}
      <circle cx="13" cy="13" r="3" fill="currentColor" />
    </svg>
  )
}
