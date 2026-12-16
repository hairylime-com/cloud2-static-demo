// Published release follow-on acceptance fixture.
// Matching-tag automatic activation acceptance v3.
// Distinct published-release acceptance revision.
const http = require('node:http');
const revision = require('node:fs').readFileSync('/opt/cloud2/revision','utf8').trim();
http.createServer((req,res)=>res.end(req.url==='/healthz'?'ok':revision)).listen(Number(process.env.PORT),'127.0.0.1');
