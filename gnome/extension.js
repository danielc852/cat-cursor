import Clutter from 'gi://Clutter';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import St from 'gi://St';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import * as PanelMenu from 'resource:///org/gnome/shell/ui/panelMenu.js';
import * as PopupMenu from 'resource:///org/gnome/shell/ui/popupMenu.js';
import {Motion} from './motion.js';
import {bounds} from './bounds.js';

const groups = [
    ['coat', 'Cat', ['Black', 'Orange tabby']],
    ['size', 'Cat size', ['Small', 'Medium', 'Large', 'Extra large']],
    ['gap', 'Pointer gap', ['Close', 'Normal', 'Wide']],
    ['speed', 'Max follow speed', ['Slow chase', 'Quick chase', 'Instant']],
];

export default class CatCursor extends Extension {
    enable() {
        this._settings = this.getSettings();
        this._motion = new Motion();
        this._active = true;
        this._options = {};
        this._indicator = new PanelMenu.Button(.5, 'Cat Cursor');
        this._icon = new St.Icon({style_class: 'system-status-icon'});
        this._indicator.add_child(this._icon);
        const menu = this._indicator.menu;
        const enabled = new PopupMenu.PopupSwitchMenuItem('Show cat', true);
        menu.addMenuItem(enabled);
        enabled.connect('toggled', (_item, on) => {
            this._active = on;
            this._motion = new Motion();
            this._actor.visible = on;
            this._schedule();
        });
        menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());
        for (const [key, label, choices] of groups) {
            this._options[key] = this._settings.get_int(key);
            const sub = new PopupMenu.PopupSubMenuMenuItem(label);
            menu.addMenuItem(sub);
            const items = choices.map(name => new PopupMenu.PopupMenuItem(name));
            const update = () => items.forEach((it, j) => it.setOrnament(
                this._options[key] === j ? PopupMenu.Ornament.DOT : PopupMenu.Ornament.NONE));
            items.forEach((it, i) => {
                sub.menu.addMenuItem(it);
                it.connect('activate', () => {
                    this._options[key] = i;
                    this._settings.set_int(key, i);
                    update();
                    if (key === 'coat')
                        this._applyCoat();
                });
            });
            update();
        }
        for (const [key, text] of [['sleep', 'Sleep when idle'], ['still', 'Reduce motion']]) {
            this._options[key] = this._settings.get_boolean(key);
            const it = new PopupMenu.PopupSwitchMenuItem(text, this._options[key]);
            menu.addMenuItem(it);
            it.connect('toggled', (_item, on) => {
                this._options[key] = on;
                this._settings.set_boolean(key, on);
            });
        }
        Main.panel.addToStatusArea(this.uuid, this._indicator);

        // A clipped, non-reactive actor can never be the target of a click.
        // Moving one preloaded atlas avoids replaying image decoders in Shell.
        this._actor = new Clutter.Actor({reactive: false, clip_to_allocation: true});
        this._actor.set_pivot_point(.5, .5);
        this._sheet = new St.Widget({reactive: false, can_focus: false});
        this._actor.add_child(this._sheet);
        Main.uiGroup.add_child(this._actor);
        this._applyCoat();
        this._schedule();
    }

    _applyCoat() {
        const name = this._options.coat ? 'Orange' : 'Black';
        this._icon.gicon = new Gio.FileIcon({file: this.dir.get_child(name + '-icon.png')});
        const uri = this.dir.get_child(name + '.png').get_uri();
        this._sheet.set_style('background-image: url("' + uri + '"); background-size: cover;');
    }

    _schedule() {
        if (this._timer)
            GLib.Source.remove(this._timer);
        this._timer = 0;
        if (!this._active)
            return;
        this._frame();
        this._timer = GLib.timeout_add(GLib.PRIORITY_DEFAULT, 17, () => {
            this._frame();
            return GLib.SOURCE_CONTINUE;
        });
    }

    _frame() {
        const [x, y, state] = global.get_pointer();
        const mon = Main.layoutManager.monitors.find(m =>
            x >= m.x && x < m.x + m.width && y >= m.y && y < m.y + m.height);
        if (!mon || Main.sessionMode.isLocked) {
            this._actor.hide();
            return;
        }
        const masks = Clutter.ModifierType;
        const buttons = (state & masks.BUTTON1_MASK ? 1 : 0) |
            (state & masks.BUTTON3_MASK ? 2 : 0) | (state & masks.BUTTON2_MASK ? 4 : 0);
        const f = this._motion.advance(x, y, buttons, GLib.get_monotonic_time() / 1e6,
            mon, this._options, bounds);
        const last = this._last;
        if (!last || last.side !== f.side) {
            this._actor.set_size(f.side, f.side);
            this._sheet.set_size(f.side * 12, f.side * bounds.length);
        }
        if (!last || last.x !== f.x || last.y !== f.y)
            this._actor.set_position(f.x, f.y);
        if (!last || f.flip !== last.flip)
            this._actor.scale_x = f.flip ? -1 : 1;
        if (!last || last.side !== f.side || last.col !== f.col || last.row !== f.row)
            this._sheet.set_position(-f.col * f.side, -f.row * f.side);
        if (!this._actor.visible)
            this._actor.show();
        this._last = f;
    }

    disable() {
        if (this._timer)
            GLib.Source.remove(this._timer);
        this._timer = 0;
        this._actor?.destroy();
        this._indicator?.destroy();
        this._actor = this._sheet = this._indicator = this._icon = null;
        this._settings = this._options = this._motion = this._last = null;
    }
}
