from fastmcp import FastMCP

mcp = FastMCP("ProjectBrocolli Python MCP Server")


@mcp.tool()
def greet(name: str) -> str:
    """Return a friendly greeting for a supplied name."""
    return f"Hello, {name}!"


if __name__ == "__main__":
    mcp.run()
