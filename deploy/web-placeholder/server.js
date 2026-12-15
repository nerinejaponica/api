// PLACEHOLDER FRONTEND: PROVES THE web CONTAINER CAN CALL THE api CONTAINER BY SERVICE NAME
const http = require('node:http');

const apiUrl = process.env.API_URL || 'http://api:8080';

// ESCAPE TEXT BEFORE PUTTING IT IN HTML
function escapeHtml(text) {
  return text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

http
  .createServer(async (_req, res) => {
    // ASK THE BACKEND FOR ITS HEALTH, GIVE UP AFTER 3 SECONDS
    let result;
    try {
      const response = await fetch(`${apiUrl}/api/health`, { signal: AbortSignal.timeout(3000) });
      result = `${response.status} ${await response.text()}`;
    } catch (err) {
      result = `gagal memanggil api: ${err.message}`;
    }

    // SHOW THE ANSWER
    res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' });
    res.end(
      `<h1>web (placeholder)</h1><p>Jawaban api dari dalam jaringan Docker (${escapeHtml(apiUrl)}):</p><pre>${escapeHtml(result)}</pre>`,
    );
  })
  .listen(3000, () => console.log('web placeholder listening on :3000'));
