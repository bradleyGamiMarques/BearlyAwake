#!/usr/bin/env node
const http = require('http');

const req = http.get({
  hostname: 'localhost',
  port: 3000,
  path: '/api/health',
  timeout: 4000,
}, (res) => {
  process.exit(res.statusCode === 200 ? 0 : 1);
});

req.on('error', () => process.exit(1));
req.on('timeout', () => {
  req.destroy();
  process.exit(1);
});
