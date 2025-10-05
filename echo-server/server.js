const http = require('http');
const url = require('url');

const server = http.createServer((req, res) => {
  const parsed = url.parse(req.url, true);
  if (parsed.pathname === '/echo') {
    const text = parsed.query.text || 'sin texto';
    res.setHeader('Content-Type', 'application/json; charset=utf-8');
    res.end(JSON.stringify({ program: 'echo-server', echo: text }));
  } else if (parsed.pathname === '/') {
    res.setHeader('Content-Type', 'text/plain; charset=utf-8');
    res.end('Echo server en Node.js. Usa /echo?text=hola');
  } else {
    res.statusCode = 404;
    res.end('Not found');
  }
});

const PORT = 3001;
server.listen(PORT, '0.0.0.0', () => console.log(`echo-server escuchando en ${PORT}`));