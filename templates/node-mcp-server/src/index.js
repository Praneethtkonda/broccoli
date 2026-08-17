import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { z } from "zod";

const server = new McpServer({ name: "projectbrocolli-node-mcp", version: "0.1.0" });

server.tool("greet", { name: z.string().describe("Name to greet") }, async ({ name }) => ({
  content: [{ type: "text", text: `Hello, ${name}!` }]
}));

await server.connect(new StdioServerTransport());
