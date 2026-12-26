package app

// activePaintFPS is the requested minimum cadence for simple, continuously
// changing paint-only effects on capable displays. The UI engine selects an
// even display divisor; a slower display draws at its own rate. This does not
// force frames at rest, change animation time, or certify physical display FPS.
const activePaintFPS = 90
