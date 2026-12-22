// Static bilingual GitHub Pages generator. No package install, no network requests.
import { readFileSync, writeFileSync, existsSync, statSync } from 'node:fs';
import { resolve, dirname, relative, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const root=resolve(dirname(fileURLToPath(import.meta.url)),'..');
const docs=resolve(root,'docs');
const readJSON=path=>JSON.parse(readFileSync(path,'utf8').replace(/^\uFEFF/,''));
const locales=readJSON(resolve(root,'tools','release-site-copy.json'));
const manifest=readJSON(resolve(docs,'spotverse','release-manifest.json'));
const base='https://3mr-ops.github.io/SpotVerse/';
const repo='https://github.com/3mr-ops/SpotVerse';
const fail=message=>{throw new Error(message)};
const args=new Set(process.argv.slice(2));
for(const flag of args)if(!['--check','--release-ready'].includes(flag))fail('Unknown argument: '+flag);
const esc=value=>String(value??'').replace(/[&<>"']/g,ch=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'})[ch]);
const formatDate=iso=>typeof iso==='string' && /^\d{4}-\d{2}-\d{2}(?:T\d{2}:\d{2}:\d{2}Z)?$/.test(iso) && !Number.isNaN(Date.parse(iso));
const string=v=>typeof v==='string'&&v.trim().length>0;
const commitOk=v=>typeof v==='string'&&/^[a-f0-9]{40}$/i.test(v);
const files=new Map();
const add=(name,body)=>files.set(name,body.trimEnd()+'\n');
const sameGitHubAsset=(tag,file,url)=>{
  if(!string(tag)||!string(file)||!string(url)||!/^[A-Za-z0-9._+-]+$/.test(file))return false;
  try {
    const u=new URL(url),expected=new URL(repo+'/releases/download/'+encodeURIComponent(tag)+'/'+encodeURIComponent(file));
    return u.href===expected.href;
  }catch{return false}
};
function approvedRelease(){
  const release=manifest.release;
  return release!==null && release.approved===true;
}
function validateManifest(strict){
  if(manifest.schemaVersion!==1||!Array.isArray(manifest.downloads)||!manifest.screenshots||Array.isArray(manifest.screenshots))fail('Malformed release manifest');
  const release=manifest.release;
  if(release!==null){
    if(!string(release.tag)||!/^[A-Za-z0-9._+-]+$/.test(release.tag)||!commitOk(release.commit)||!formatDate(release.validatedAt))fail('Invalid release tag, source commit, or validation date');
    if(release.sourceUrl!==repo+'/tree/'+encodeURIComponent(release.tag))fail('Release source must link to the matching repository tag');
    if(release.approved!==true)fail('A release object may be present only after actual approval');
  }
  if(!release&&manifest.downloads.length)fail('Direct downloads are disabled until the release is approved');
  const combinations=new Set();
  for(const a of manifest.downloads){
    if(!['windows','macos'].includes(a.platform)||!['x64','arm64'].includes(a.arch))fail('Unsupported download platform/architecture');
    const key=a.platform+'-'+a.arch;
    if(combinations.has(key))fail('Duplicate download '+key);
    combinations.add(key);
    if(a.platform==='windows'&&a.arch!=='x64')fail('Windows ARM64 cannot be listed without separate platform support');
    if(a.tested!==true||a.packaged!==true||!string(a.testEvidence)||!string(a.notesEn)||!string(a.notesAr)||!['verified','notarized','signed','unsigned'].includes(a.signing))fail('Missing platform test evidence, package status, signing disclosure or localized notes for '+key);
    if(!sameGitHubAsset(release.tag,a.name,a.url)||typeof a.sha256!=='string'||!/^[a-fA-F0-9]{64}$/.test(a.sha256)||!Number.isSafeInteger(a.sizeBytes)||a.sizeBytes<=0)fail('Invalid immutable URL, size or SHA-256 for '+key);
  }
  const ids=new Set(locales.en.shots.map(s=>s[0]));
  for(const [id,s] of Object.entries(manifest.screenshots)){
    if(!ids.has(id))fail('Unknown screenshot slot '+id);
    if(!string(s.file)||!/^spotverse\/release\/[A-Za-z0-9._-]+\.(png|webp|jpg)$/i.test(s.file))fail('Invalid screenshot path for '+id);
    const path=resolve(docs,s.file);
    if(!path.startsWith(docs+sep)||!existsSync(path)||!statSync(path).isFile())fail('Screenshot is absent: '+id);
    if(statSync(path).size>4*1024*1024)fail('Screenshot must be under 4 MiB: '+id);
    if(!Number.isInteger(s.width)||!Number.isInteger(s.height)||s.width<400||s.height<240||!string(s.altEn)||!string(s.altAr)||!string(s.captionEn)||!string(s.captionAr)||!string(s.credits)||!formatDate(s.capturedAt)||!commitOk(s.sourceCommit)||!['windows','macos'].includes(s.platform)||s.noPersonalData!==true||s.rightsCleared!==true||s.verified!==true)fail('Missing screenshot review or accessible metadata for '+id);
    if(s.music&&(!string(s.music.trackCredit)||s.music.cleanVerified!==true||typeof s.music.chartSource!=='string'||!/^https:\/\//.test(s.music.chartSource)||!formatDate(s.music.chartDate)))fail('Missing non-explicit music and chart-source verification for '+id);
    if(release&&s.sourceCommit!==release.commit)fail('Screenshot is not from the approved release source: '+id);
  }
  if(strict){
    const missing=[];
    if(!approvedRelease())missing.push('approved release manifest');
    if(!combinations.has('windows-x64'))missing.push('tested Windows x64 artifact');
    if(!combinations.has('macos-arm64'))missing.push('tested macOS Apple silicon artifact');
    for(const id of ids)if(!manifest.screenshots[id])missing.push('verified screenshot: '+id);
    const musicCaptures=['hero','lyrics-frost','stage'].filter(id=>manifest.screenshots[id]?.music?.cleanVerified===true);
    if(musicCaptures.length===0)missing.push('at least one verified non-explicit charted music capture');
    if(missing.length)fail('Release site BLOCKED: '+missing.join('; '));
  }
}
validateManifest(args.has('--release-ready') || approvedRelease());

const icons={
 lyrics:'<rect x="3.5" y="3.5" width="17" height="17" rx="3"/><path d="M7.5 8h9M7.5 12h7M7.5 16h9"/>',
 grid:'<rect x="3.5" y="3.5" width="7" height="7" rx="1.5"/><rect x="13.5" y="3.5" width="7" height="7" rx="1.5"/><rect x="3.5" y="13.5" width="7" height="7" rx="1.5"/><rect x="13.5" y="13.5" width="7" height="7" rx="1.5"/>',
 record:'<circle cx="12" cy="12" r="8.5"/><circle cx="12" cy="12" r="3"/><path d="M12 5.5a6.5 6.5 0 0 1 6.5 6.5M12 18.5A6.5 6.5 0 0 1 5.5 12"/>',
 tune:'<path d="M5 6h14M5 12h14M5 18h14"/><circle cx="9" cy="6" r="2" fill="#171919"/><circle cx="15" cy="12" r="2" fill="#171919"/><circle cx="9" cy="18" r="2" fill="#171919"/>',
 language:'<path d="M3 5.5h11M8.5 3.5v2M5.5 9c1.2 3.3 4.1 5.8 7.5 7.1M12 6c-.7 5.3-3.4 8.5-8 10.1M14 20l4-9 4 9m-6.3-3h4.6"/>',
 windows:'<path d="M3 4.5l8-1v8.5H3zM13 3.3l8-1.1V12h-8zM3 14h8v8.5l-8-1zM13 14h8v9.8l-8-1.1z"/>',
 macos:'<rect x="2.5" y="3.5" width="19" height="14" rx="2"/><path d="M9 20.5h6M12 17.5v3"/>'
};
const svg=id=>'<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false">'+icons[id]+'</svg>';
const tag=(name,a='',children='')=>'<'+name+(a?' '+a:'')+'>'+children+'</'+name+'>';
const brand='<img src="spotverse/icon.png" width="31" height="31" alt=""><bdi dir="ltr">SpotVerse</bdi>';
function header(l){
  const home=l.lang==='ar'?'ar.html':'index.html';
  return '<a class="skip" href="#content">'+esc(l.skip)+'</a><header class="header"><div class="shell header-inner"><a class="brand" href="'+home+'" aria-label="SpotVerse">'+brand+'</a><nav class="nav" aria-label="'+esc(l.navLabel)+'">'+l.nav.map(([href,t])=>'<a href="'+href+'">'+esc(t)+'</a>').join('')+'</nav><div class="header-actions"><a class="lang" href="'+l.alternatePath+'" hreflang="'+(l.lang==='en'?'ar':'en')+'" aria-label="'+esc(l.alternateLabel)+'">'+esc(l.alternate)+'</a><a href="#download" class="cta">'+esc(l.get)+'</a></div></div></header>';
}
const illustration=l=>'<div class="illustration" role="img" aria-label="'+esc(l.illustrationAlt)+'"><div class="illus-sidebar" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i></div><div class="illus-main" aria-hidden="true"><div class="illus-title"></div><div class="illus-grid"><i class="illus-cover"></i><i class="illus-cover"></i><i class="illus-cover"></i></div><div class="illus-bars"><b></b><b></b><b></b></div></div><div class="illus-player" aria-hidden="true"><span></span><i></i><b></b><i></i><span></span></div></div>';
function image(l,s,lazy=true){
 const alt=l.lang==='ar'?s.altAr:s.altEn;
 return '<a href="'+esc(s.file)+'" aria-label="'+esc(l.viewFull+': '+alt)+'"><img src="'+esc(s.file)+'" width="'+s.width+'" height="'+s.height+'" alt="'+esc(alt)+'" '+(lazy?'loading="lazy" decoding="async"':'fetchpriority="high"')+'></a>';
}
function captureMeta(l,s){
 const credits=s.music?s.credits+' · '+s.music.trackCredit:s.credits;
 return '<small class="shot-meta">'+esc(l.shotTaken)+' <bdi dir="ltr">'+esc(s.capturedAt.slice(0,10))+'</bdi> · <bdi dir="ltr">'+esc(s.platform==='windows'?'Windows':'macOS')+'</bdi> · '+esc(credits)+'</small>';
}
function hero(l){
 const s=manifest.screenshots.hero;
 const heroCaption=s?(l.lang==='ar'?s.captionAr:s.captionEn):l.illustrationLabel;
 const visual=s?image(l,s,false):illustration(l);
 return '<section class="hero" id="overview"><div><div class="eyebrow"><span class="pulse-dot"></span>'+esc(l.eyebrow)+'</div><h1>'+esc(l.heroTitle)+'</h1><p class="lead">'+esc(l.heroLead)+'</p><div class="actions"><a class="cta" href="#download">'+esc(l.get)+' <span aria-hidden="true">↓</span></a><a class="cta cta-secondary" href="#features">'+esc(l.heroAction)+'</a></div><p class="hero-note">'+esc(l.heroNote)+'</p></div><div class="hero-art"><figure class="figure hero-figure">'+visual+'<figcaption>'+esc(heroCaption)+'</figcaption></figure>'+(s?captureMeta(l,s):'')+'</div></section><div class="strip">'+l.strip.map((text,i)=>'<div><span class="number" dir="ltr">0'+(i+1)+'</span><strong>'+esc(text)+'</strong></div>').join('')+'</div>';
}
function sectionHead(l,id){
 const s=l.sections[id];
 return '<div class="section-head"><div><div class="eyebrow"><span class="pulse-dot"></span>'+esc(s.eyebrow)+'</div><h2>'+esc(s.title)+'</h2><p>'+esc(s.desc)+'</p></div><span class="section-index">'+esc(s.index)+'</span></div>';
}
const section=(l,id,body)=>'<section id="'+id+'" class="section">'+sectionHead(l,id)+body+'</section>';
function features(l){
 return section(l,'features','<div class="bento">'+l.features.map(f=>'<article class="card'+(f.wide?' wide':'')+'"><div class="feature-icon">'+svg(f.icon)+'</div><h3>'+esc(f.title)+'</h3><p>'+esc(f.desc)+'</p><span class="tag">'+esc(f.tag)+'</span></article>').join('')+'</div>');
}
function mini(cls){
 return '<div class="theme-mini '+esc(cls)+'" aria-hidden="true"><div class="tm-side"><i></i><i></i><i></i><i></i></div><div class="tm-main"><div class="tm-title"></div><div class="tm-cards"><i></i><i></i><i></i></div><div class="tm-player"></div></div></div>';
}
function themes(l){
 return section(l,'themes','<div class="theme-band">'+l.themes.map(([cls,name,description])=>'<figure class="theme-panel">'+mini(cls)+'<figcaption class="theme-caption"><strong><bdi dir="ltr">'+esc(name)+'</bdi></strong><small>'+esc(description)+'</small></figcaption></figure>').join('')+'</div>');
}
function gallery(l){
 return section(l,'gallery','<div class="gallery">'+l.shots.map(([id,title,desc])=>{
   const s=manifest.screenshots[id];
   const visual=s?image(l,s):'<div class="placeholder"><span>'+esc(l.pendingImage)+'</span><small>'+esc(l.pendingImageNote)+'</small></div>';
   const caption=s?(l.lang==='ar'?s.captionAr:s.captionEn):desc;
   return '<figure class="shot">'+visual+'<figcaption><strong>'+esc(title)+'</strong><p>'+esc(caption)+'</p>'+(s?captureMeta(l,s):'')+'</figcaption></figure>';
 }).join('')+'</div>');
}
const artifactSize=n=>(n/1024/1024).toFixed(1)+' MiB';
function signingText(l,a){
 const labels=l.lang==='ar'?{verified:'تم التحقق من الحزمة',signed:'موقّع رقمياً',notarized:'موثّق من Apple',unsigned:'غير موقّع رقمياً'}:{verified:'Package verified',signed:'Digitally signed',notarized:'Apple-notarized',unsigned:'Not code-signed'};
 return labels[a.signing];
}
function platform(l,id,title,desc){
 const list=manifest.downloads.filter(a=>a.platform===id);
 const status=list.length?l.released:approvedRelease()?l.notAvailable:l.preview;
 const dl=list.length?'<div class="artifact-list">'+list.map(a=>{
    const architecture=a.arch==='arm64'?'Apple silicon (ARM64)':id==='macos'?'Intel (x64)':'x64';
    const note=l.lang==='ar'?a.notesAr:a.notesEn;
    return '<div class="artifact"><div class="artifact-info"><strong><bdi dir="ltr">'+esc(architecture)+'</bdi></strong><span class="micro" dir="ltr">'+esc(artifactSize(a.sizeBytes))+'</span></div><p>'+esc(note)+' · '+esc(signingText(l,a))+'</p><a class="cta" href="'+esc(a.url)+'">'+esc(l.download)+' <span aria-hidden="true">↓</span><span class="sr-only"></span></a><small class="checksum"><bdi dir="ltr">'+esc(l.hash)+' '+esc(a.sha256)+'</bdi></small></div>';
 }).join('')+'</div>':'<span class="disabled-cta">'+esc(approvedRelease()?l.notAvailable:l.releaseReview)+'</span>';
 return '<article class="card platform"><div class="platform-top"><div class="platform-icon">'+svg(id)+'</div><span class="status'+(list.length?' ready':'')+'">'+esc(status)+'</span></div><h3><bdi dir="ltr">'+esc(title)+'</bdi></h3><p class="download-info">'+esc(desc)+'</p>'+dl+'</article>';
}
function downloads(l){
 const r=manifest.release;
 const note=r&&approvedRelease()?l.releaseComplete:l.releasePending;
 const version=r&&approvedRelease()?'<p class="notice">'+esc(l.releaseTag)+' <bdi dir="ltr">'+esc(r.tag)+'</bdi> · <a href="'+esc(r.sourceUrl)+'">'+esc(l.source)+'</a></p>':'';
 return section(l,'download','<div class="download-panel">'+platform(l,'windows',l.windowsTitle,l.winDesc)+platform(l,'macos',l.macTitle,l.macDesc)+'</div><div class="release-note" role="note"><i aria-hidden="true">●</i><p><strong>'+esc(l.releaseNote)+':</strong> '+esc(note)+'</p></div>'+version+'<p class="notice"><a href="'+repo+'/releases">'+esc(l.releaseFallback)+'</a></p>');
}
function faq(l){
 return section(l,'faq','<div class="faq-grid">'+l.faq.map(([q,a])=>'<details><summary>'+esc(q)+'</summary><p>'+esc(a)+'</p></details>').join('')+'</div>');
}
function footer(l){
 const home=l.lang==='ar'?'ar.html':'index.html';
 return '<footer class="shell footer"><div class="footer-layout"><div><a class="brand" href="'+home+'">'+brand+'</a><p>'+esc(l.footerIntro)+'</p><p>'+esc(l.copyright)+'</p></div><div class="footer-links"><a href="'+repo+'">'+esc(l.repo)+'</a><a href="'+repo+'/releases">'+esc(l.releaseNotes)+'</a><a href="'+repo+'/issues">'+esc(l.issues)+'</a><a href="https://www.gnu.org/licenses/agpl-3.0.html">'+esc(l.license)+'</a><a href="https://github.com/margbug01/MySpotify">'+esc(l.credit)+'</a></div></div></footer>';
}
function page(l){
 const canonical=l.lang==='ar'?base+'ar.html':base;
 const robots=approvedRelease()?'index,follow':'noindex,nofollow';
 return '<!doctype html>\n<html lang="'+l.lang+'" dir="'+l.dir+'">\n<head>\n<meta charset="utf-8">\n<meta name="viewport" content="width=device-width, initial-scale=1">\n<title>'+esc(l.title)+'</title>\n<meta name="description" content="'+esc(l.description)+'">\n<meta name="robots" content="'+robots+'">\n<meta name="theme-color" content="#0c0d0e">\n<link rel="canonical" href="'+canonical+'">\n<link rel="alternate" hreflang="en" href="'+base+'">\n<link rel="alternate" hreflang="ar" href="'+base+'ar.html">\n<link rel="alternate" hreflang="x-default" href="'+base+'">\n<link rel="icon" href="spotverse/icon.png">\n<link rel="stylesheet" href="spotverse/release.css">\n<meta property="og:title" content="'+esc(l.title)+'">\n<meta property="og:description" content="'+esc(l.description)+'">\n<meta property="og:type" content="website">\n<meta property="og:url" content="'+canonical+'">\n</head>\n<body>\n'+header(l)+'\n<main class="shell" id="content">\n'+[hero(l),features(l),themes(l),gallery(l),downloads(l),faq(l)].join('\n')+'\n</main>\n'+footer(l)+'\n</body>\n</html>';
}
add('index.html',page(locales.en));
add('ar.html',page(locales.ar));

const redirects={
 'en.html':'index.html','it.html':'index.html',
 'setup.html':'index.html#download','gallery.html':'index.html#gallery','faq.html':'index.html#faq',
 'desktop-lyrics.html':'index.html#features','desktop-lyrics-en.html':'index.html#features','desktop-lyrics-it.html':'index.html#features',
 'taskbar.html':'index.html#features','compare.html':'index.html#faq','compare-en.html':'index.html#faq','compare-it.html':'index.html#faq'
};
for(const [file,target] of Object.entries(redirects)){
 add(file,'<!doctype html>\n<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>SpotVerse</title><link rel="canonical" href="'+base+target+'"><meta http-equiv="refresh" content="0;url='+target+'"></head><body><p><a href="'+target+'">Continue to SpotVerse</a></p></body></html>');
}
add('sitemap.xml','<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">\n'+[base,base+'ar.html'].map(u=>'<url><loc>'+u+'</loc><xhtml:link rel="alternate" hreflang="en" href="'+base+'"/><xhtml:link rel="alternate" hreflang="ar" href="'+base+'ar.html"/></url>').join('\n')+'\n</urlset>');
const llms='# SpotVerse\n\nIndependent, open-source desktop music player with synchronized lyrics, flexible artwork and themes, desktop player controls and English/Arabic interface options. Based on MySpotify; not affiliated with Spotify. Platform availability and package details are shown only for verified releases.\n\n- [English overview]('+base+')\n- [Arabic overview]('+base+'ar.html)\n- [Downloads and requirements]('+base+'#download)\n- [Real application screenshots]('+base+'#gallery)\n- [FAQ and account considerations]('+base+'#faq)\n- [Source]('+repo+')\n- [Releases]('+repo+'/releases)';
add('llms.txt',llms);
add('llms-full.txt',llms+'\n\nSpotify playback and services require Internet access. Translation behavior, taskbar integration, and other features differ by platform. There is no verified live Spotify Friend Activity integration in SpotVerse.');

function validateGenerated(){
 const all=new Set(files.keys());
 for(const [name,body] of files){
  if(!name.endsWith('.html'))continue;
  const ids=[...body.matchAll(/\bid="([^"]+)"/g)].map(m=>m[1]);
  if(new Set(ids).size!==ids.length)fail('Duplicate HTML ID in '+name);
  for(const [,anchor] of body.matchAll(/\b(?:href|src)="([^"]+)"/g)){
    if(/^(https?:|mailto:|data:)/i.test(anchor))continue;
    if(anchor.startsWith('#')){if(!ids.includes(anchor.slice(1)))fail('Missing in-page link '+name+' '+anchor);continue}
    const [file,id]=anchor.split('#',2);
    if(!all.has(file)&&!existsSync(resolve(docs,file)))fail('Missing local asset '+name+' '+anchor);
    if(id&&all.has(file)&&!files.get(file).includes('id="'+id+'"'))fail('Missing target fragment '+name+' '+anchor)
  }
  if(!approvedRelease()&&body.includes(repo+'/releases/download/'))fail('Draft unexpectedly contains direct download');
 }
 for(const l of Object.values(locales)){
   const pageBody=files.get(l.lang==='ar'?'ar.html':'index.html');
   if(!pageBody.includes('lang="'+l.lang+'" dir="'+l.dir+'"'))fail('Incorrect locale or direction');
   if(!pageBody.includes('class="lang" href="'+l.alternatePath+'"'))fail('Missing language switch');
   if(/[\u0000-\u0008\u000B\u000C\u000E-\u001F\uFFFD]/.test(pageBody))fail('Unexpected control or replacement character: '+l.lang);
 }
}
validateGenerated();
if(args.has('--check')){
 for(const [name,body] of files){
   const path=resolve(docs,name);
   if(!existsSync(path)||readFileSync(path,'utf8').replace(/^\\uFEFF/,'').replace(/\\r\\n/g,'\\n')!==body)fail('Outdated generated file: '+name);
 }
}else{
 for(const [name,body] of files)writeFileSync(resolve(docs,name),body,'utf8');
}
console.log((args.has('--check')?'Checked':'Built')+' '+files.size+' pages and indexes; locales: en LTR, ar RTL; manifest: '+(approvedRelease()?'approved '+manifest.release.tag:'DRAFT, direct downloads disabled'));
