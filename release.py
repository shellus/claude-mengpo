"""Build portable archives from a clean checkout using Python 3 and Go."""
import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import tempfile
import zipfile

version = sys.argv[1]
if not re.fullmatch(r"v\d+\.\d+\.\d+", version):
    raise SystemExit("expected vX.Y.Z")
out = Path("dist") / version
out.mkdir(parents=True, exist_ok=True)
sums = []
for system in ("windows", "linux", "darwin"):
    for arch in ("amd64", "arm64"):
        windows = system == "windows"
        stem = f"claude-mengpo-{version}-{system}-{arch}"
        archive = out / (stem + (".zip" if windows else ".tar.gz"))
        with tempfile.TemporaryDirectory() as tmp:
            binary = Path(tmp) / ("claude-mengpo.exe" if windows else "claude-mengpo")
            subprocess.run(["go", "build", "-trimpath", "-buildvcs=false",
                            "-ldflags", f"-s -w -X main.version={version}", "-o", binary, "."],
                           env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"), check=True)
            files = [binary, Path("README.md"), Path("LICENSE")]
            if windows:
                with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as z:
                    for path in files:
                        z.write(path, path.name)
            else:
                with tarfile.open(archive, "w:gz") as t:
                    for path in files:
                        info = t.gettarinfo(str(path), arcname=path.name)
                        info.mode = 0o755 if path == binary else 0o644
                        info.uid = info.gid = 0
                        info.uname = info.gname = ""
                        with path.open("rb") as f:
                            t.addfile(info, f)
        sums.append(f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}\n")
        print(archive, flush=True)
(out / "SHA256SUMS").write_bytes("".join(sums).encode())
