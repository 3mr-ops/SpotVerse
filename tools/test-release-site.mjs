// Offline browser QA for the static release site; never attaches to an existing browser.
import {spawn} from 'node:child_process';
import {mkdtempSync,existsSync,readFileSync,writeFileSync,mkdirSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {resolve,dirname,join,basename} from 'node:path';
import {fileURLToPath,pathToFileURL} from 'node:url';
import assert from 'node:assert/strict';

const root=resolve(dirname(fileURLToPath(import.meta.url)),'..');
const output=resolve(process.argv[2]||join(root,'website-qa'));
mkdirSync(output,{recursive:true});
const browser=process.env.SPOTVERSE_QA_BROWSER || (process.platform==='win32'?'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe':'/usr/bin/chromium');
if(!existsSync(browser))throw new Error('Set SPOTVERSE_QA_BROWSER to an existing Chromium/Edge executable.');
// Use disposable local browser data, never the owner's browser profile.
const profile=mkdtempSync(join(output,'qa-browser-'));
const child=spawn(browser,['--headless=new','--disable-gpu','--no-first-run','--no-default-browser-check','--disable-background-networking','--disable-extensions','--disable-sync','--metrics-recording-only','--renderer-process-limit=1','--no-proxy-server','--remote-debugging-address=127.0.0.1','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore',windowsHide:true});
const delay=ms=>new Promise(r=>setTimeout(r,ms));
let socket,seq=0;
const pending=new Map();
async function until(fn,limit=12000){
 const deadline=Date.now()+limit;
 while(Date.now()<deadline){
  try{const x=await fn();if(x)return x}catch{}
  await delay(80);
 }
 throw new Error('Timed out waiting for isolated local browser');
}
const send=(method,params={})=>new Promise((res,rej)=>{
 const id=++seq,timer=setTimeout(()=>{pending.delete(id);rej(new Error('Timeout: '+method))},9000);
 pending.set(id,{res,rej,timer});
 socket.send(JSON.stringify({id,method,params}));
});
async function evaluate(expression){
 const r=await send('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});
 if(r.exceptionDetails)throw new Error('Browser test JavaScript failed');
 return r.result.value;
}
const results=[];
try{
 const port=Number(await until(()=>existsSync(join(profile,'DevToolsActivePort'))?readFileSync(join(profile,'DevToolsActivePort'),'utf8').split(/\r?\n/)[0]:false));
 assert(port>0&&port<65536);
 const targets=await until(async()=>{
  const r=await fetch('http://127.0.0.1:'+port+'/json/list');
  return (await r.json()).find(t=>t.type==='page');
 });
 assert(new URL(targets.webSocketDebuggerUrl).hostname==='127.0.0.1');
 socket=new WebSocket(targets.webSocketDebuggerUrl);
 await new Promise((res,rej)=>{socket.addEventListener('open',res,{once:true});socket.addEventListener('error',rej,{once:true})});
 socket.addEventListener('message',e=>{
   const m=JSON.parse(e.data),p=pending.get(m.id);
   if(p){pending.delete(m.id);clearTimeout(p.timer);m.error?p.rej(new Error(m.error.message)):p.res(m.result)}
 });
 await send('Page.enable');
 await send('Runtime.enable');
 const viewports=[{name:'desktop',w:1440,h:960},{name:'phone',w:390,h:844},{name:'narrow',w:320,h:720}];
 for(const lang of ['en','ar']){
   const file=lang==='en'?'index.html':'ar.html';
   for(const v of viewports){
     await send('Emulation.setDeviceMetricsOverride',{width:v.w,height:v.h,deviceScaleFactor:1,mobile:false});
     const url=pathToFileURL(resolve(root,'docs',file)).href;
     await send('Page.navigate',{url});
     await until(()=>evaluate('location.href.startsWith('+JSON.stringify(url)+')&&document.readyState==="complete"'));
     const result=await evaluate('(async()=>{await document.fonts.ready; const d=document.documentElement;const main=document.querySelector("main");const h=document.querySelector("h1");const hrect=h.getBoundingClientRect();const brand=document.querySelector(".brand").getBoundingClientRect();const summary=document.querySelector("summary");const details=summary.parentElement;summary.click();const faqOpened=details.open;summary.click();return {lang:d.lang,dir:d.dir,width:innerWidth,scrollWidth:d.scrollWidth,bodyScrollWidth:document.body.scrollWidth,mainScrollWidth:main.scrollWidth,mainWidth:main.clientWidth,heroInBounds:hrect.left>=-1&&hrect.right<=innerWidth+1,brandInBounds:brand.left>=-1&&brand.right<=innerWidth+1,faqOpened,languageHref:document.querySelector(".lang").getAttribute("href"),badImages:[...document.images].filter(im=>im.complete&&im.naturalWidth===0).length,missingAlts:[...document.images].filter(im=>!im.hasAttribute("alt")).length,sectionCount:document.querySelectorAll("main section").length,downloadAnchor:!!document.getElementById("download")}})()');
     assert.equal(result.lang,lang);
     assert.equal(result.dir,lang==='ar'?'rtl':'ltr');
     assert.equal(result.width,v.w,'Exact viewport width');
     assert(result.scrollWidth<=v.w+1,'Page horizontal overflow: '+lang+'/'+v.name+' '+JSON.stringify(result));
     assert(result.bodyScrollWidth<=v.w+1,'Body horizontal overflow');
     assert(result.mainScrollWidth<=result.mainWidth+1,'Main content horizontal overflow');
     assert(result.heroInBounds&&result.brandInBounds,'Hero or header cropped');
     assert(result.faqOpened&&result.downloadAnchor);
     assert.equal(result.languageHref,lang==='ar'?'index.html':'ar.html');
     assert.equal(result.badImages,0);
     assert.equal(result.missingAlts,0);
     assert.equal(result.sectionCount,6);
     if(v.name!=='narrow'){
       const png=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});
       writeFileSync(join(output,lang+'-'+v.name+'.png'),Buffer.from(png.data,'base64'));
     }
     results.push({lang,viewport:v.name,...result});
     console.log('PASS '+lang+' '+v.name+' '+v.w+'px, no horizontal overflow');
   }
 }
 writeFileSync(join(output,'results.json'),JSON.stringify(results,null,2)+'\n');
 console.log('Browser QA: '+results.length+' exact viewports, local files only.');
}finally{
 for(const p of pending.values()){clearTimeout(p.timer);p.rej(new Error('Browser closing'))}
 if(socket&&socket.readyState===WebSocket.OPEN){
  try{socket.send(JSON.stringify({id:++seq,method:'Browser.close'}));socket.close()}catch{}
 }
 if(!child.killed&&child.exitCode===null){
  await delay(400);
  if(child.exitCode===null)child.kill();
 }
 // Clean only the disposable profile we just created after the local process exits.
 if(dirname(resolve(profile))===resolve(output)&&basename(profile).startsWith('qa-browser-')){try{rmSync(profile,{recursive:true,force:true})}catch{console.warn('Disposable QA browser profile could not be removed; output retained.')}}
}
