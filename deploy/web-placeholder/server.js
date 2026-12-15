// PLACEHOLDER FRONTEND: PROVES THE web CONTAINER CAN CALL THE api CONTAINER BY SERVICE NAME
const http = require('node:http');

const apiUrl = process.env.API_URL || 'http://api:8080';

http
  .createServer(async (_req, res) => {
    // ASK THE BACKEND FOR ITS HEALTH, GIVE UP AFTER 3 SECONDS
    let result;
    try {
      const response = await fetch(`${apiUrl}/api/health`, { signal: AbortSignal.timeout(3000) });
      result = `${response.status} ${(await response.text()).trim()}`;
    } catch (err) {
      result = `gagal memanggil api: ${err.message}`;
    }

    // ANSWER WITH PLAIN TEXT, NOT HTML, SO NOTHING FROM THE api RESPONSE CAN RUN AS A SCRIPT IN THE BROWSER
    res.writeHead(200, { 'content-type': 'text/plain; charset=utf-8', 'x-content-type-options': 'nosniff' });
    res.end(`web (placeholder)\napi url: ${apiUrl}\napi answer: ${result}\n`);
  })
  .listen(3000, () => console.log('web placeholder listening on :3000'));
