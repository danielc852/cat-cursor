"""Read the exported themes with libXcursor, without applying any desktop setting."""
import ctypes as c
from pathlib import Path
import os
import sys

root = Path(sys.argv[1] if len(sys.argv) > 1 else "out/Linux").resolve()
os.environ["XCURSOR_PATH"] = str(root)

class Frame(c.Structure):
    _fields_ = [(k, c.c_uint32) for k in
                ("version", "size", "width", "height", "xhot", "yhot", "delay")] + [
        ("pixels", c.POINTER(c.c_uint32))]

class Frames(c.Structure):
    _fields_ = [("count", c.c_int), ("images", c.POINTER(c.POINTER(Frame)))]

lib = c.CDLL("libXcursor.so.1")
load = lib.XcursorFilenameLoadImages
load.argtypes = [c.c_char_p, c.c_int]
load.restype = c.POINTER(Frames)
lookup = lib.XcursorLibraryLoadImages
lookup.argtypes = [c.c_char_p, c.c_char_p, c.c_int]
lookup.restype = c.POINTER(Frames)
lib.XcursorImagesDestroy.argtypes = [c.POINTER(Frames)]
lib.XcursorImagesDestroy.restype = None

for coat in ("Black", "Orange"):
    theme = "CatCursor-" + coat
    name = root / theme / "cursors/left_ptr"
    # The release installer includes generic pointer aliases as symlinks.
    for alias in (["left_ptr", "arrow", "default", "top_left_arrow"] if len(sys.argv) > 1 else ["left_ptr"]):
        result = lookup(alias.encode(), theme.encode(), 48)
        assert result, f"theme lookup failed for {theme}/{alias}"
        try:
            assert result.contents.count == 24
            assert result.contents.images[0].contents.width == 72
        finally:
            lib.XcursorImagesDestroy(result)
    for size in (24, 32, 48, 64, 96):
        result = load(bytes(name), size)
        assert result, f"failed to load {name}"
        try:
            frames = result.contents
            assert frames.count == 24
            for i in range(frames.count):
                frame = frames.images[i].contents
                assert frame.size == size and frame.delay == 117
                n = size * 3 // 2
                assert (frame.width, frame.height) == (n, n)
                assert (frame.xhot, frame.yhot) == (n // 24, int(n * .59 + .5))
                assert frame.pixels[frame.yhot * n + frame.xhot] >> 24
            print(f"{coat} at {size}: verified {frames.count} frames with a fixed hotspot")
        finally:
            lib.XcursorImagesDestroy(result)
