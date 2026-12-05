import os, json, urllib.request
base=os.environ.get("TERMUX_MCP_URL","http://127.0.0.1:3000")
token=os.environ.get("TERMUX_MCP_TOKEN","")
req=urllib.request.Request(base+"/health", headers={"Authorization": f"Bearer {token}"} if token else {})
print(json.load(urllib.request.urlopen(req, timeout=10)))
