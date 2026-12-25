"""Test the X11 build's own menu on a private X server and session bus."""
from pathlib import Path
import json
import os
import subprocess
import sys
import tempfile
import time

if os.environ.get("CAT_CURSOR_TEST_XVFB") != "1":
    sys.exit("This test requires an isolated Xvfb display and CAT_CURSOR_TEST_XVFB=1.")
if len(sys.argv) != 3 or sys.argv[2] != "--inside-test-bus":
    app = sys.argv[1] if len(sys.argv) > 1 else "out/catcursor-linux-amd64"
    sys.exit(subprocess.call(["dbus-run-session", "--", sys.executable,
                              __file__, app, "--inside-test-bus"]))

from gi.repository import Gio, GLib

connection = Gio.bus_get_sync(Gio.BusType.SESSION, None)
watcher = "org.kde.StatusNotifierWatcher"
menu = "com.canonical.dbusmenu"
dbus = "org.freedesktop.DBus"
client = None


def call(name, path, interface, method, args):
    reply = connection.call_sync(name, path, interface, method, args, None,
                                 Gio.DBusCallFlags.NONE, 1800, None)
    return reply.unpack()


def register(conn, sender, path, interface, method, args, reply):
    global client
    client = (sender, args.unpack()[0] + "/menu")
    reply.return_value(GLib.Variant("()", ()))


info = Gio.DBusNodeInfo.new_for_xml(f"""
<node><interface name="{watcher}">
  <method name="RegisterStatusNotifierItem"><arg type="s" direction="in"/></method>
</interface></node>""")
connection.register_object("/StatusNotifierWatcher", info.interfaces[0], register)
assert call(dbus, "/org/freedesktop/DBus", dbus, "RequestName",
            GLib.Variant("(su)", (watcher, 4))) == (1,)


def layout():
    _, tree = call(*client, menu, "GetLayout", GLib.Variant("(iias)", (0, -1, [])))
    labels = {}

    def walk(node):
        index, props, children = node
        if "label" in props:
            labels[props["label"]] = (index, props)
        for child in children:
            walk(child)

    walk(tree)
    return labels


def until(predicate):
    context = GLib.MainContext.default()
    deadline = time.monotonic() + 4
    while time.monotonic() < deadline:
        while context.pending():
            context.iteration(False)
        assert proc.poll() is None, "app closed during test"
        if predicate():
            return
        time.sleep(.025)
    raise AssertionError(f"timed out waiting for tray, found {list(layout()) if client else 'no icon'}")


def click(label):
    index, _ = layout()[label]
    call(*client, menu, "Event", GLib.Variant("(isvu)",
         (index, "clicked", GLib.Variant("i", 0), 0)))
    print("Selected", label)


with tempfile.TemporaryDirectory() as config:
    env = dict(os.environ, XDG_SESSION_TYPE="x11", XDG_CONFIG_HOME=config)
    prefs = Path(config) / "cat-cursor-desktop/preferences.json"
    proc = subprocess.Popen([sys.argv[1]], env=env)
    try:
        until(lambda: client is not None)
        until(lambda: "Orange tabby" in layout())
        for label, key, value in [("Orange tabby", "Coat", 1), ("Large", "Size", 78),
                                  ("Instant", "Speed", 100), ("Reduce motion", "Still", True)]:
            click(label)
            until(lambda: prefs.exists() and json.loads(prefs.read_text())[key] == value)
            until(lambda: layout()[label][1].get("toggle-state") == 1)
        click("Pause cat")
        until(lambda: "Resume cat" in layout())
        click("Resume cat")
        until(lambda: "Pause cat" in layout())
        click("Settings…")
        time.sleep(.3)
        click("Reset preferences")
        until(lambda: json.loads(prefs.read_text())["Coat"] == 0)
        click("Quit Cat Cursor")
        assert proc.wait(timeout=4) == 0
        print("X11 tray actions and saved settings passed.")
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=3)
