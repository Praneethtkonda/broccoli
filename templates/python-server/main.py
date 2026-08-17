from fastapi import FastAPI


app = FastAPI(title="ProjectBrocolli Python Server")


@app.get("/health")
def health() -> dict[str, str]:
    """Liveness endpoint for local development and deployment checks."""
    return {"status": "ok"}


@app.get("/")
def root() -> dict[str, str]:
    return {"message": "Hello from ProjectBrocolli"}
