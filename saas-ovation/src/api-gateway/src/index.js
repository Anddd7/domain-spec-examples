const { createGatewayServer } = require("./server");

const port = Number(process.env.PORT || 3000);
const server = createGatewayServer();

server.listen(port, () => {
  process.stdout.write(`api-gateway listening on :${port}\n`);
});
