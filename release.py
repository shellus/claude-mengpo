"""Package the standalone script and its SHA-256 checksum."""

from hashlib import sha256
from pathlib import Path

from claude_mengpo import VERSION

if __name__ == "__main__":
    source = Path(__file__).with_name("claude_mengpo.py")
    out = source.parent / "dist" / f"v{VERSION}"
    out.mkdir(exist_ok=True, parents=True)
    data = source.read_text(encoding="utf-8").encode("utf-8")
    compile(data, source.name, "exec")
    (out / source.name).write_bytes(data)
    (out / "SHA256SUMS").write_bytes(
        f"{sha256(data).hexdigest()}  {source.name}\n".encode()
    )
    print(out)
