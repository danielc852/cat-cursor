"""Read every release archive in memory. No app is started or installed."""
from hashlib import sha256
from pathlib import Path, PurePosixPath
from struct import unpack_from
import json
import plistlib
import tarfile
import zipfile

dist = Path(__file__).resolve().parents[1] / "dist"


def safe_paths(paths):
    assert len(paths) == len(set(paths))
    for name in paths:
        path = PurePosixPath(name)
        assert not path.is_absolute() and ".." not in path.parts
        assert "\\" not in name and ":" not in name


def archive(name):
    zipped = zipfile.ZipFile(dist / name)
    safe_paths(zipped.namelist())
    assert zipped.testzip() is None
    return zipped


def windows(arch, cpu):
    with archive("CatCursor-Windows" + arch + ".zip") as z:
        exe = z.read("CatCursor.exe")
        if not arch:
            assert exe == (dist / "CatCursor.exe").read_bytes()
        assert exe[:2] == b"MZ"
        offset, = unpack_from("<I", exe, 60)
        assert unpack_from("<4sH", exe, offset) == (b"PE\0\0", cpu)
        assert unpack_from("<H", exe, offset + 24 + 68) == (2,)  # GUI
        assert b".rsrc" in exe[:2048] and b">permonitorv2" in exe.lower()
        assert b'level="asInvoker" uiAccess="false"' in exe
        for coat in ["Black", "Orange"]:
            root = "Cursors/" + coat
            still = z.read(root + ".cur")
            assert unpack_from("<3H", still) == (0, 2, 4)
            ani = z.read(root + ".ani")
            assert ani[:4] == b"RIFF" and ani[8:12] == b"ACON"
            assert unpack_from("<I", ani, 4)[0] == len(ani) - 8
            assert still in ani
        assert z.read("READ ME.txt") and z.read("THIRD-PARTY.txt")
        print("Windows", arch or "x64", "GUI, icon, manifest and both cursor formats passed")


def mac():
    with archive("CatCursor-macOS-universal.zip") as z:
        root = "Cat Cursor.app/Contents/"
        info = plistlib.loads(z.read(root + "Info.plist"))
        name = root + "MacOS/" + info["CFBundleExecutable"]
        assert z.getinfo(name).external_attr >> 16 & 0o111 == 0o111
        assert info["LSUIElement"] and info["LSMinimumSystemVersion"] == "14.0"
        icon = z.read(root + "Resources/" + info["CFBundleIconFile"])
        assert unpack_from(">4sI", icon) == (b"icns", len(icon))
        binary = z.read(name)
        assert unpack_from(">2I", binary) == (0xcafebabe, 2)
        end = 48
        for i, cpu in enumerate([0x1000007, 0x100000c]):
            arch, sub, base, length, align = unpack_from(">5I", binary, 8 + i * 20)
            assert arch == cpu and base >= end and base % (1 << align) == 0
            end = base + length
            assert end <= len(binary)
            assert unpack_from("<4I", binary, base) == (0xfeedfacf, cpu, sub, 2)
            count, total = unpack_from("<2I", binary, base + 16)
            pos, signed = base + 32, False
            for _ in range(count):
                cmd, n = unpack_from("<II", binary, pos)
                assert n >= 8 and pos + n <= end
                if cmd == 0x1d:
                    offset, size = unpack_from("<II", binary, pos + 8)
                    assert offset + size <= length
                    assert unpack_from(">I", binary, base + offset)[0] == 0xfade0cc0
                    signed = True
                pos += n
            assert pos == base + 32 + total
            if i == 1:
                assert signed, "ARM64 slice missing linker ad hoc signature"
        assert end == len(binary)
        print("macOS bundle, executable bits, Intel and Apple silicon Mach-O headers passed")


def linux(arch, cpu):
    with tarfile.open(dist / ("CatCursor-Linux" + arch + ".tar.gz"), "r:gz") as tar:
        safe_paths(tar.getnames())
        root = "CatCursor/"

        def read(name):
            member = tar.getmember(root + name)
            assert member.isfile()
            return tar.extractfile(member).read()

        assert all(m.name.startswith(root) for m in tar)
        for item in tar:
            if item.issym():
                assert item.linkname == "left_ptr"
            else:
                assert item.isfile()
        for path in ["cat-cursor", "install-themes.sh"]:
            assert tar.getmember(root + path).mode & 0o111 == 0o111
        assert b"\r" not in read("install-themes.sh")
        elf = read("cat-cursor")
        assert elf[:6] == b"\x7fELF\x02\x01" and unpack_from("<H", elf, 18) == (cpu,)
        assert read("CatCursor-GNOME.zip") == (dist / "CatCursor-GNOME.zip").read_bytes()
        for coat in ["Black", "Orange"]:
            theme = "themes/CatCursor-" + coat + "/"
            assert b"[Icon Theme]" in read(theme + "index.theme")
            cursor = read(theme + "cursors/left_ptr")
            assert cursor.startswith(b"Xcur") and unpack_from("<I", cursor, 12) == (120,)
            for alias in ["default", "arrow", "top_left_arrow"]:
                assert tar.getmember(root + theme + "cursors/" + alias).issym()
        print("Linux", arch or "x86-64", "executable, extension, installer and cursor themes passed")


def gnome():
    with archive("CatCursor-GNOME.zip") as z:
        manifest = json.loads(z.read("metadata.json"))
        assert manifest["uuid"] == "cat-cursor@desktop.local"
        assert "46" in manifest["shell-version"]
        assert z.read("schemas/gschemas.compiled").startswith(b"GVariant")
        assert z.read("schemas/" + manifest["settings-schema"] + ".gschema.xml")
        for path in ["extension.js", "motion.js"]:
            assert z.read(path) == (dist.parent / "gnome" / path).read_bytes()
        rows = json.loads(z.read("bounds.js").decode().split(" = ")[1].strip().rstrip(";"))
        assert len(rows) == 19
        for coat in ["Black", "Orange"]:
            assert unpack_from(">II", z.read(coat + ".png"), 16) == (152 * 12, 152 * len(rows))
            assert unpack_from(">II", z.read(coat + "-icon.png"), 16) == (64, 64)
        print("GNOME metadata, schema, sprites and source files passed")


def source():
    with archive("CatCursor-Source.zip") as z:
        root = "CatCursor/"
        for path in z.namelist():
            assert path.startswith(root)
            relative = path[len(root):]
            assert not set(relative.split("/")) & {".tools", "dist", "out", ".git", "__pycache__"}
            assert not relative.endswith((".syso", ".exe", ".log"))
            if relative != "THIRD-PARTY.txt":
                assert z.read(path) == (dist.parent / relative).read_bytes()
        assert z.read(root + "cmd/release/main.go") and z.read(root + "go.mod")
        assert z.read(root + "README.md") and z.read(root + "tests/packages.py")
        assert z.read(root + "docs/demo.gif").startswith(b"GIF89a")
        print("Source archive matches working files and includes no built apps or private folders")


def checksums():
    seen = set()
    for line in (dist / "SHA256SUMS").read_text().splitlines():
        digest, name = line.split("  ")
        safe_paths([name])
        assert name not in seen
        seen.add(name)
        assert sha256((dist / name).read_bytes()).hexdigest() == digest, name
    assert seen == {p.name for p in dist.iterdir() if p.is_file() and p.name != "SHA256SUMS"}
    print(len(seen), "SHA-256 checksums passed")


if __name__ == "__main__":
    checksums()
    windows("", 0x8664)
    windows("-arm64", 0xaa64)
    mac()
    linux("", 62)
    linux("-arm64", 183)
    gnome()
    source()
