const { createGatewayServer, loadConfig } = require("./server");

const config = loadConfig(process.env);
const server = createGatewayServer(config);

server.listen(config.port, () => {
  console.log(`api-gateway listening on :${config.port}`);
});
