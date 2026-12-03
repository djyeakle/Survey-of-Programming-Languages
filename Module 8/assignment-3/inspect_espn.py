import pandas as pd
from pathlib import Path
from io import StringIO

html = Path("espn.html").read_text(encoding="utf-8")
try:
    tables = pd.read_html(StringIO(html))
except ValueError:
    raise SystemExit("No HTML tables found in the saved page.")
for i, table in enumerate(tables):
    print(f"Table {i}: {table.shape}")
    print(table.head(3).to_string(index=False))
    table.to_csv(f"espn_table_{i}.csv", index=False)