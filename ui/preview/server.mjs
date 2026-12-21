import http from "node:http";
import {readFile} from "node:fs/promises";
import {build} from "esbuild";
const runtime=await build({entryPoints:["preview/runtime.jsx"],bundle:true,write:false,define:{"process.env.NODE_ENV":'"development"'}});
const apps=["checkout-api","catalog-indexer","payment-worker","edge-gateway","cluster-config","order-events"].map((name,i)=>({metadata:{name,namespace:"argocd"},spec:{project:["commerce","platform"][i%2],destination:{name:["eu-west","us-east"][i%2]}},status:{health:{status:i===2?"Progressing":"Healthy"},sync:{status:i===2?"OutOfSync":"Synced"}}}));
const routes=new Map([
 ["/",["text/html",await readFile("preview/index.html")]],
 ["/runtime.js",["text/javascript",runtime.outputFiles[0].contents]],
 ["/extension-argoorbit.js",["text/javascript",await readFile("dist/extension-argoorbit.js")]],
 ["/api/v1/applications",["application/json",JSON.stringify({items:apps})]]
]);
http.createServer((req,res)=>{const entry=routes.get(req.url.split("?")[0]);if(!entry){res.writeHead(404).end();return}res.writeHead(200,{"content-type":entry[0]}).end(entry[1])}).listen(4173,"127.0.0.1");
