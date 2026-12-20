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
  const dual = ['ps5', 'ps4', 'ps3', 'ps2', 'ps1'].includes(sys),
    cube = sys === 'cube'
  const controller = dual || cube || ['xbox', 'xbone', 'x360', 'xbog'].includes(sys)
  const kind = hardware(sys).kind
  const clamshell = ['3ds', 'new3ds', 'ds', 'dsi'].includes(sys)
  const vertical = ['gb', 'gbc', 'pmini', 'playdate'].includes(sys)
  const portable = kind === 'handheld' && !clamshell && !vertical && sys !== 'gba'
  const round = ['snes', 'n64', 'md', 'dc', 'saturn', 'wii', 'wiiu', 'pce', 'a7800', '32x'].includes(sys)
  const light = ['snes', 'nes', 'dc', 'wii', 'pce', 'ps1'].includes(sys)
  const next = sys === 'sw2'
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
      {(sys === 'sw' || next) && (
        <g transform={next ? 'translate(0 -1) rotate(-5 150 80)' : 'translate(0 -1) rotate(-9 150 80)'}>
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
            {next ? (
              <>
                <rect x="61" y="32" width="178" height="96" fill="#081328" />
                <path
                  d="M54 136Q162 128 199 20M27 125Q153 115 183 17"
                  stroke="#47e0ff"
                  strokeWidth="6"
                  fill="none"
                />
                <path
                  d="M150 137Q245 66 220 0M169 136Q255 90 235 21"
                  fill="none"
                  stroke="#ff7645"
                  strokeWidth="6"
                />
                <text
                  x="147"
                  y="102"
                  fontWeight="800"
                  fontFamily="Space"
                  fontSize="68"
                  fill="#fff"
                  stroke="#06132c"
                  strokeWidth="2"
                >
                  2
                </text>
              </>
            ) : (
              <image href="/art/sol.webp" width="254" height="102" x="2" y="29" />
            )}
            <rect x="61" y="32" width="178" height="96" fill={fill('shine')} />
          </g>
          <path d="M46 18H35A29 29 0 0 0 6 47v64a29 29 0 0 0 29 29H46Z" fill={fill(next ? 'ink' : 'l')} />
          <path
            d="M254 18h11a29 29 0 0 1 29 29v64a29 29 0 0 1-29 29h-11Z"
            fill={fill(next ? 'ink' : 'r')}
          />
          {next && (
            <>
              <circle cx="26" cy="56" r="16" fill="#55d9ed" />
              <circle cx="274" cy="96" r="16" fill="#ff7343" />
              <path d="M45 25v105" stroke="#55d9ed" strokeWidth="3" />
              <path d="M255 25v105" stroke="#ff7d47" strokeWidth="3" />
            </>
          )}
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
            fill={
              sys === 'ps5' || light || sys === 'x360' ? fill('white') : cube ? fill('tone') : fill('ink')
            }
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
      {clamshell && (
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

      {vertical && (
        <g transform="rotate(10 150 80)">
          <path
            d="M110 8H189Q198 8 198 18V121Q198 155 167 155H111Q103 155 103 146V16Q103 8 110 8"
            fill="#080d19"
            transform="translate(0 3)"
          />
          <path
            d="M110 5H189Q198 5 198 15V118Q198 152 167 152H111Q103 152 103 143V13Q103 5 110 5"
            fill={sys === 'gb' ? fill('white') : fill('tone')}
            stroke="#ccd9ff77"
            strokeWidth="1.5"
          />
          <rect x="111" y="15" width="79" height="67" rx="6" fill="#222636" />
          <rect x="124" y="21" width="53" height="50" rx="2" fill={sys === 'gb' ? '#97b759' : '#9cdef0'} />
          <path d="M124 68V52h9v-6h8v7h10V41h7V35h9v10h10v23Z" fill="#1c353b80" />
          <path d="M132 33h12m-6-3h4M163 26h6" stroke="#fff9" strokeWidth="3" />
          <circle cx="117" cy="37" r="1.9" fill="#ff6844" />
          {dpad(124, 106)}
          <circle cx="166" cy="109" r="6.8" fill="#891c50" />
          <circle cx="182" cy="101" r="6.8" fill="#891c50" />
          <path d="M135 131l7-3m6 3 7-3" stroke="#49536c" strokeLinecap="round" strokeWidth="4" />
          <path
            d="M171 132l4 10m0-13 4 10m0-13 4 10m0-13 4 10"
            stroke="#27314799"
            strokeLinecap="round"
            strokeWidth="2.7"
          />
        </g>
      )}
      {portable && (
        <g transform="rotate(-8 150 80)">
          <rect x="30" y="26" width="240" height="114" rx="42" fill="#070b12" />
          <rect
            x="30"
            y="20"
            width="240"
            height="114"
            rx="42"
            fill={fill('ink')}
            stroke={c}
            strokeWidth="2"
          />
          <rect x="80" y="33" width="140" height="86" rx="9" fill="#090e1a" stroke="#656779" />
          <image
            href="/art/sol.webp"
            x="86"
            y="39"
            width="128"
            height="73"
            preserveAspectRatio="xMidYMid slice"
          />
          <rect x="86" y="39" width="128" height="73" fill={fill('shine')} />
          {dpad(55, 69)}
          {keys(245, 70, 11, true)}
          {sys === 'vita' && (
            <>
              {stick(62, 104, 9)}
              {stick(237, 104, 9)}
            </>
          )}
          <path d="M110 125h17m48 0h17" stroke={c} strokeLinecap="round" strokeWidth="3" />
        </g>
      )}
      {kind === 'home' && !controller && (
        <g transform="rotate(-8 150 80)">
          <rect
            x="40"
            y="43"
            width="220"
            height="91"
            rx={round ? 43 : 11}
            fill="#090d16"
            stroke="#777e92"
            strokeWidth="1.2"
          />
          <rect
            x="40"
            y="32"
            width="220"
            height="95"
            rx={round ? 44 : 10}
            fill={light ? fill('white') : fill('ink')}
            stroke="#d4e8ff88"
            strokeWidth="1.7"
          />
          <rect
            x="48"
            y="39"
            width="204"
            height="80"
            rx={round ? 38 : 7}
            fill={light ? '#a4afbd' : '#252a36'}
          />
          {dpad(86, 81)}
          <path
            d="M120 48h59m-59 9h59m-59 9h59"
            stroke={c}
            strokeWidth="6"
            strokeLinecap="round"
            opacity=".8"
          />
          <rect x="118" y="75" width="63" height="22" rx="6" fill="#121829" stroke={c} />
          <path d="M128 86h14m13 0h14" stroke="#8c9ab6" strokeWidth="5" strokeLinecap="round" />
          {round ? (
            keys(215, 80, 15, true)
          ) : (
            <>
              <circle cx="201" cy="88" r="12" fill="#101725" />
              <circle cx="228" cy="77" r="12" fill="#101725" />
              <circle cx="201" cy="86" r="10" fill={c} />
              <circle cx="228" cy="75" r="10" fill={c} />
            </>
          )}
          <path d="M132 108h34" stroke="#8c9ab6" strokeWidth="3" strokeDasharray="3 3" />
        </g>
      )}
      {kind === 'computer' && sys !== 'pc' && (
        <g transform="rotate(-7 150 80)">
          <rect x="68" y="8" width="164" height="110" rx="13" fill={fill('ink')} stroke="#a9b8d977" />
          <rect x="79" y="17" width="123" height="86" rx="10" fill="#081327" stroke={c} />
          <path
            d="M93 33h85M93 42h37M93 60h64M93 69h51M93 85h7"
            stroke={c}
            strokeWidth="4"
            strokeDasharray="7 1"
          />
          <rect x="80" y="18" width="121" height="84" rx="9" fill={fill('shine')} />
          <path d="M210 54h12m-12 6h12m-12 6h12m-12 6h12m-12 6h12" stroke="#0c1321" strokeWidth="3" />
          <circle cx="215" cy="95" r="3" fill={c} />
          <path d="M54 110h192l19 31-4 6H39l-4-6Z" fill={fill('ink')} stroke={c} />
          <path
            d="M61 118h179m-183 8h186m-191 8h193"
            stroke="#c7d1de"
            strokeWidth="6"
            strokeDasharray="10 2"
          />
          <rect x="110" y="131" width="78" height="6" fill={c} />
        </g>
      )}
      {kind === 'mobile' && (
        <g transform="rotate(-13 150 80)">
          <rect x="108" y="4" width="84" height="151" rx="16" fill="#101729" stroke={c} strokeWidth="3" />
          <rect x="114" y="10" width="72" height="139" rx="13" fill={fill('tone')} />
          <path d="M139 16h22m-23 126h24" stroke="#181f28" strokeLinecap="round" strokeWidth="5" />
          <circle cx="150" cy="78" r="24" fill="#17192d88" />
          <path d="m143 66 20 12-20 12Z" fill="#fff" />
        </g>
      )}
      {kind === 'arcade' && (
        <g transform="rotate(6 150 80)">
          <path d="M98 5h106l-9 85 15 20v44H90v-44l16-20Z" fill={fill('ink')} stroke={c} strokeWidth="3" />
          <rect x="103" y="12" width="94" height="16" rx="3" fill={c} />
          <path d="M122 19h56" stroke="#292139" strokeWidth="8" strokeDasharray="6 4" />
          <image
            href="/art/sol.webp"
            x="113"
            y="35"
            width="74"
            height="51"
            preserveAspectRatio="xMidYMid slice"
          />
          <path d="M95 111h111m-82-3V94" stroke="#c0c3d3" strokeWidth="4" />
          <circle cx="124" cy="90" r="7" fill="#e85e59" />
          <circle cx="168" cy="102" r="5" fill="#fea538" />
          <circle cx="181" cy="100" r="5" fill="#85de81" />
          <rect x="141" y="120" width="18" height="27" rx="3" fill="#0c1325" stroke="#8490a4" />
          <path d="M150 126v12" stroke={c} strokeWidth="3" />
        </g>
      )}
      {kind === 'vr' && (
        <g transform="rotate(-9 150 80)">
          <path d="M72 92V64C72 0 228 0 228 64V92" stroke={fill('ink')} strokeWidth="22" fill="none" />
          <path
            d="M85 51H215Q242 51 242 81L233 116Q229 133 207 133H176L150 114L125 133H92Q70 133 67 115L58 80Q58 51 85 51"
            fill={fill('tone')}
            stroke={c}
            strokeWidth="2"
          />
          <rect x="83" y="62" width="134" height="45" rx="18" fill="#171e2b" />
          <rect x="83" y="62" width="134" height="45" rx="18" fill={fill('shine')} />
          <circle cx="100" cy="84" r="7" fill={c} />
          <circle cx="200" cy="84" r="7" fill={c} />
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
