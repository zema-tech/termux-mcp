import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js";
const transport = new StdioClientTransport({ command: "termux-mcp", args: [] });
const client = new Client({ name: "termux-mcp-example", version: "1.0.0" });
await client.connect(transport);
console.log(await client.listTools());
await client.close();
