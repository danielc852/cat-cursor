// Run go run ./cmd/assets once, then node --test tests/motion.mjs.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {Motion} from '../gnome/motion.js';
import {bounds} from '../out/Gnome/bounds.js';

const display = {x: 0, y: 0, width: 1600, height: 900};
const other = {x: -1900, y: -360, width: 1900, height: 1200};
const defaults = {size: 1, gap: 1, speed: 1, sleep: true, still: false};

function setup(options = {}) {
    const motion = new Motion();
    let now = 10;
    const opts = {...defaults, ...options};
    function step(x = 800, y = 450, buttons = 0, monitor = display, dt = 1 / 60) {
        now += dt;
        const frame = motion.advance(x, y, buttons, now, monitor, opts, bounds);
        assert.ok(Number.isInteger(frame.row) && frame.row >= 0 && frame.row < bounds.length);
        assert.ok(Number.isInteger(frame.col) && frame.col >= 0 && frame.col < 12);
        const [left, top, right, bottom] = bounds[frame.row];
        const size = frame.side / 2;
        const ox = frame.x + size, oy = frame.y + Math.round(1.25 * size);
        const scale = size / 76;
        assert.ok(ox + (frame.flip ? -right : left) * scale >= monitor.x);
        assert.ok(oy + top * scale >= monitor.y);
        assert.ok(ox + (frame.flip ? -left : right) * scale <= monitor.x + monitor.width);
        assert.ok(oy + bottom * scale <= monitor.y + monitor.height);
        return frame;
    }
    return {step, motion};
}

test('click, grab, reach, wake and sleep use distinct poses', () => {
    const {step, motion} = setup();
    assert.equal(step().row, 0);
    for (let i = 0; i < 425; i++) step();
    assert.equal(step().row, 6);
    assert.equal(step(801).row, 7);
    assert.equal(step(801, 450, 1).row, 3);
    assert.equal(step(803, 450, 1).row, 3);
    assert.equal(step(910, 410, 1).row, 5);
    assert.equal(motion.x, 910);
    assert.equal(motion.y, 410);
    step(910, 410);
    assert.equal(step(910, 410, 2).row, 4);
    for (let i = 0; i < 425; i++) step(910, 410);
    // A right-facing nap gets its own artwork to avoid mirroring the Zs.
    const nap = step(910, 410);
    assert.equal(nap.row, 18);
    assert.equal(nap.flip, false);
    assert.equal(step(910, 410, 0, display, 3).row, 0);
});

test('running direction follows horizontal, vertical and diagonal input', () => {
    for (const [dx, dy, expected] of [
        [-90, 0, 13], [90, 0, 13], [0, 90, 11], [0, -90, 17],
        [-90, 54, 2], [90, 54, 2], [-90, -54, 15], [90, -54, 15],
    ]) {
        const {step} = setup();
        step();
        const f = step(800 + dx, 450 + dy);
        assert.equal(f.row, expected);
        if (dx) assert.equal(f.flip, dx > 0);
    }
});

test('screen changes, corners and all sizes keep the visible artwork on screen', () => {
    for (const size of [0, 1, 2, 3]) {
        const {step, motion} = setup({size});
        for (const m of [other, display, other]) {
            step(m.x + 450, m.y + 400, 0, m);
            assert.equal(motion.x, m.x + 450);
            assert.equal(motion.y, m.y + 400);
            for (const x of [m.x, m.x + m.width - 1]) {
                for (const y of [m.y, m.y + m.height - 1]) {
                    step(x, y, 0, m);
                    step(x, y, 1, m);
                    step(x, y, 2, m);
                    for (let i = 0; i < 440; i++) step(x, y, 0, m);
                }
            }
        }
    }
});

test('preference switches and return from pause', () => {
    const {step, motion} = setup({still: true, speed: 0});
    step();
    const last = step(500, 600, 1);
    assert.equal(motion.x, 500);
    assert.equal(last.row, 0);
    for (let i = 0; i < 450; i++) assert.deepEqual(step(500, 600), last);
    const fast = setup({speed: 2, sleep: false});
    fast.step();
    fast.step(330, 680);
    assert.equal(fast.motion.x, 330);
    for (let i = 0; i < 450; i++) fast.step();
    assert.equal(fast.step().row, 0);
    const slow = setup({speed: 0});
    slow.step();
    slow.step(950, 450);
    assert.ok(slow.motion.x > 800 && slow.motion.x < 950);
});

test('gentle and rapid repeated reversals have different reactions', () => {
    for (const [delta, row] of [[4, 8], [35, 9]]) {
        const {step} = setup();
        let pos = 800, f = step();
        for (let i = 0; i < 6; i++) {
            for (let j = 0; j < 5; j++) {
                pos += i % 2 ? -delta : delta;
                f = step(pos);
            }
        }
        assert.equal(f.row, row);
    }
});
