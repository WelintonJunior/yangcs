from huggingface_hub import HfFileSystem, hf_hub_download
import duckdb

df = duckdb.sql("""
SELECT *
FROM 'hf://datasets/blanchon/cs2_dataset_demo/data/*.parquet'
LIMIT 5
""").fetchdf()

print(df.T)