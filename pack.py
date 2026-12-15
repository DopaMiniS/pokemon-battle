from pathlib import Path
import gzip
data=Path("index.html").read_bytes()
assert b"window.ART_DATA=" in data and b"const Controls=" in data and data.rstrip().endswith(b"</html>")
Path("desktop/game.gz").write_bytes(gzip.compress(data,compresslevel=6,mtime=0))
