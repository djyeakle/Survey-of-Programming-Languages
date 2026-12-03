import pandas as pd
import streamlit as st

st.title("NFL Regular-Season Passing Leaders")
df = pd.read_csv("espn_table_0.csv")
if df.empty:
    st.warning("No passing records available.")
    st.stop()
n = st.slider("Number of players", 1, len(df), min(10, len(df))) if len(df) > 1 else 1
leaders = df.nlargest(n, "YDS")
st.metric("Leading passer", leaders.iloc[0]["Name"])
st.bar_chart(leaders.set_index("Name")["YDS"])
st.dataframe(leaders, hide_index=True)
st.caption("Source: ESPN; data reflects the downloaded release.")