/** token is one shell argument in the FlagPatch figure. */
interface Token {
  text: string
  /** y is the token's center. */
  y: number
  /** to is the height of the socket the token plugs into. */
  to: number
  focal?: boolean
}

const tokens: Token[] = [
  { text: 'add', y: 92, to: 196 },
  { text: '"Buy milk"', y: 144, to: 232 },
  { text: '--tag home', y: 196, to: 268 },
  { text: '--book work', y: 248, to: 92, focal: true },
]

/**
 * FlagPatch shows which command each argument of one line sets. The focal wire
 * is a parent flag typed after the subcommand, which still reaches the parent.
 */
export function FlagPatch() {
  return (
    <figure className="figure">
      <svg
        viewBox="0 0 440 300"
        role="img"
        aria-label={
          'Diagram of notes add "Buy milk" --tag home --book work. The add command receives the argument "Buy milk" and --tag home, while --book work at the end of the line sets the book flag on the parent notes App.'
        }
      >
        <text className="mono tl" x="0" y="22">
          <tspan className="tm">$ </tspan>notes add "Buy milk" --tag home --book
          work
        </text>

        {/* The two commands and their fields. */}
        <rect className="node" x="262" y="44" width="177" height="72" rx="8" />
        <text className="t" x="280" y="68">
          notes
        </text>
        <text className="tm end" x="424" y="68">
          App
        </text>
        <text className="mono tl" x="280" y="97">
          book
        </text>
        <text className="mono te end" x="424" y="97">
          work
        </text>
        <rect className="node" x="262" y="172" width="177" height="120" rx="8" />
        <text className="t" x="280" y="201">
          add
        </text>
        <text className="tm end" x="424" y="201">
          Command
        </text>
        <text className="mono tl" x="280" y="237">
          args[0]
        </text>
        <text className="mono t end" x="424" y="237">
          Buy milk
        </text>
        <text className="mono tl" x="280" y="273">
          tag
        </text>
        <text className="mono t end" x="424" y="273">
          home
        </text>

        {/* The focal wire comes last so that it crosses over the others. */}
        {tokens.map(({ text, y, to, focal }) => {
          const wire = `M126 ${y} C 196 ${y}, 192 ${to}, 262 ${to}`
          return (
            <g key={text}>
              <path className="gap" d={wire} />
              <path className={focal ? 'wire live' : 'wire'} d={wire} />
              <rect
                className={focal ? 'node focal' : 'node'}
                x="1"
                y={y - 19}
                width="125"
                height="38"
                rx="8"
              />
              <text className="mono t" x="16" y={y + 5}>
                {text}
              </text>
              <circle className="port" cx="126" cy={y} r="3.5" />
              <circle className="port" cx="262" cy={to} r="3.5" />
            </g>
          )
        })}
      </svg>
    </figure>
  )
}

/** stages are the steps of the deploy example, by row and column. */
const stages = [
  { row: 0, col: 0, text: 'deploy flags' },
  { row: 0, col: 1, text: 'push flags' },
  { row: 1, col: 0, text: 'open' },
  { row: 1, col: 1, text: 'check' },
  { row: 2, col: 1, text: 'push', focal: true },
  { row: 3, col: 1, text: 'clean up' },
  { row: 3, col: 0, text: 'close' },
]

const rows = ['Parse', 'Before', 'Action', 'After']

/**
 * RunOrder shows the path of one run through a parent and a subcommand: down
 * through parsing and Before, then back up through After.
 */
export function RunOrder() {
  const x = (col: number) => 92 + col * 178
  const y = (row: number) => 44 + row * 70
  return (
    <figure className="figure run-order">
      <svg
        viewBox="0 0 420 304"
        role="img"
        aria-label="Execution order for deploy push. First parse flags for deploy and then push, run Before for deploy and then push, run the push Action, and finally run After for push and then deploy."
      >
        <defs>
          <marker
            id="arrow"
            viewBox="0 0 8 8"
            refX="7"
            refY="4"
            markerWidth="7"
            markerHeight="7"
            orient="auto"
          >
            <path className="head" d="M0 0 8 4 0 8z" />
          </marker>
        </defs>
        <text className="t mid" x={x(0) + 72} y="20">
          deploy
        </text>
        <text className="t mid" x={x(1) + 72} y="20">
          push
        </text>
        {rows.map((name, row) => (
          <text key={name} className="tm" x="0" y={y(row) + 26}>
            {name}
          </text>
        ))}
        <path className="wire" markerEnd="url(#arrow)" d="M236 64H268" />
        <path
          className="wire"
          markerEnd="url(#arrow)"
          d="M342 84V91Q342 99 334 99H172Q164 99 164 107V112"
        />
        <path className="wire" markerEnd="url(#arrow)" d="M236 134H268" />
        <path className="wire" markerEnd="url(#arrow)" d="M342 154V182" />
        <path className="wire" markerEnd="url(#arrow)" d="M342 224V252" />
        <path className="wire" markerEnd="url(#arrow)" d="M270 274H238" />
        {stages.map(({ row, col, text, focal }) => (
          <g key={`${row}-${col}`}>
            <rect
              className={focal ? 'node focal' : 'node'}
              x={x(col)}
              y={y(row)}
              width="144"
              height="40"
              rx="8"
            />
            <text className="mono tl mid" x={x(col) + 72} y={y(row) + 25}>
              {text}
            </text>
          </g>
        ))}
      </svg>
    </figure>
  )
}
