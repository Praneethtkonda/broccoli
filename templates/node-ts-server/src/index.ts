import Fastify from "fastify";

const app = Fastify({ logger: true });

app.get("/health", async () => ({ status: "ok" }));
app.get("/", async () => ({ message: "Hello from ProjectBrocolli" }));

await app.listen({ port: Number(process.env.PORT ?? 3000), host: "0.0.0.0" });
