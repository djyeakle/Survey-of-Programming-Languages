import requests
from bs4 import BeautifulSoup
import pandas as pd
from io import StringIO

url = "http://127.0.0.1:8000/practice.html"
response = requests.get(url, timeout=20)
response.raise_for_status()
soup = BeautifulSoup(response.text, "html.parser")
table = soup.find("table")
if table is None:
    raise SystemExit("No HTML table found.")
df = pd.read_html(StringIO(str(table)))[0]
df = df.sort_values("PassYards", ascending=False)
print(df.to_string(index=False))
df.to_csv("scraped_players.csv", index=False)