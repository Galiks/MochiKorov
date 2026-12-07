import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const css = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), 'App.css'),
  'utf8'
)

describe('App.css layout fixes', () => {
  it('BUG 8: cardDeal animation does NOT rotate market cards', () => {
    // Extract the cardDeal keyframes block.
    const match = css.match(/@keyframes\s+cardDeal\s*{([^}]*)}/)
    expect(match).toBeTruthy()
    expect(match[1]).not.toMatch(/rotate/)
  })

  it('BUG 8: .market-card base rule has no rotation transform', () => {
    const block = css.match(/\.market-card\s*{([^}]*)}/)
    expect(block).toBeTruthy()
    expect(block[1]).not.toMatch(/rotate/)
  })

  it('BUG 8: deactivated cards are not rotated at an angle', () => {
    const block = css.match(/\.market-card\.card-deactivated[^{]*{([^}]*)}/)
    expect(block).toBeTruthy()
    expect(block[1]).not.toMatch(/rotate/)
  })

  it('BUG 8: market cards are laid out in an aligned grid', () => {
    const block = css.match(/\.market-grid\s*{([^}]*)}/)
    expect(block).toBeTruthy()
    expect(block[1]).toMatch(/grid/)
    expect(block[1]).toMatch(/grid-template-columns/)
  })

  it('BUG 6: game layout is a vertical flex column (windows stacked in order)', () => {
    const block = css.match(/\.game-layout\s*{([^}]*)}/)
    expect(block).toBeTruthy()
    expect(block[1]).toMatch(/flex-direction:\s*column/)
  })
})
