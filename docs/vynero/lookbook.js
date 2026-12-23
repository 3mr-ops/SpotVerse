"use strict";
(() => {
  const ar = document.documentElement.lang === "ar";
  const copy = ar ? {
    previous:"السابق", next:"التالي", full:"عرض الصورة كاملة", real:"لقطة حقيقية من معاينة ويندوز 1.3.0", pending:"لقطات إضافية لم تُلتقط بعد:", appearance:"المظاهر", modes:"أنماط العرض", details:"تفاصيل وتجارب", newStyles:"12 نمطاً جديداً", classic:"8 أنماط كلاسيكية", horizontal:"أفقي", vertical:"عمودي", fixture:"معاينات حقيقية من محرك عرض Vynero · 1.3.1 · بيانات تجريبية", classicFixture:"معاينة حقيقية من محرك العرض · نمط كلاسيكي", verticalUnavailable:"المعاينة العمودية غير متاحة لهذا النمط", choice:"اختر شكلاً", show:"اختر المعاينة", title:"المعاينة الحالية", count:"من", no:"بدون صورة"
  } : {
    previous:"Previous", next:"Next", full:"View full size", real:"Actual Windows capture · 1.3.0 Preview", pending:"Captures still to come:", appearance:"App appearances", modes:"Visualizer modes", details:"Inside the app", newStyles:"12 new styles", classic:"8 classics", horizontal:"Horizontal", vertical:"Vertical", fixture:"Real Vynero renderer previews · 1.3.1 · demo track", classicFixture:"Real renderer preview · classic appearance", verticalUnavailable:"Vertical preview not captured for this classic style", choice:"Choose a look", show:"Choose a preview", title:"Current preview", count:"of", no:"No capture"
  };
  const el = (tag, cls, value) => {const node=document.createElement(tag);if(cls)node.className=cls;if(value!==undefined)node.textContent=value;return node;};
  const makeButton=(label,cls)=>{const b=el("button",cls,label);b.type="button";return b;};
  const figData=fig=>{
    const img=fig.querySelector("img");
    const title=fig.querySelector("figcaption strong")?.textContent.trim() || fig.querySelector("figcaption")?.textContent.trim() || "";
    return {title, description:fig.querySelector("figcaption p")?.textContent.trim() || "", img:img?.getAttribute("src")||"", alt:img?.getAttribute("alt")||title, width:Number(img?.getAttribute("width")||1800), height:Number(img?.getAttribute("height")||968), slot:fig.dataset.captureSlot||"", group:fig.dataset.group||"", vertical:fig.dataset.vertical||"", fixture:fig.dataset.fixture||""};
  };
  const format = new Intl.NumberFormat(ar?"ar":"en",{useGrouping:false});
  const colorFor = item => {
    const s=(item.slot||item.title).toLowerCase();
    if(/chrome|theme-05/.test(s)) return "#9180c3";
    if(/pixel|theme-03/.test(s)) return "#69afbe";
    if(/y2k|theme-06/.test(s)) return "#b0c5d6";
    if(/nothing|theme-04/.test(s)) return "#e84e55";
    if(/velvet|midnight|theme-08/.test(s)) return "#b782a7";
    if(/signal|theme-07/.test(s)) return "#e9b864";
    if(/material|theme-12/.test(s)) return "#bd8aa9";
    if(/frost|theme-02/.test(s)) return "#89a5c7";
    return "#9aa8ab";
  };
  function showcase(section, groups, options={}) {
    if (!groups.length || !groups[0].items.length) return;
    const wrap=el("div",`lookbook ${options.player?"player-lookbook":""}`);
    const rail=el("aside","lookbook-rail");
    const railLabel=el("div","lookbook-rail-label",options.player?copy.choice:copy.show);
    const tabs=el("div","lookbook-tabs");tabs.setAttribute("role","group");tabs.setAttribute("aria-label",copy.choice);
    const list=el("div","lookbook-selector");list.setAttribute("role","group");list.setAttribute("aria-label",copy.show);
    rail.append(railLabel,tabs,list);
    const stage=el("div","lookbook-stage");
    const head=el("div","lookbook-stage-head");const heading=el("div","lookbook-stage-heading");const kicker=el("div","lookbook-stage-kicker",options.player?"TASKBAR":"VYNERO / LOOKBOOK");if(ar)kicker.textContent=options.player?"شريط المهام":"VYNERO / المعرض";const name=el("h3","lookbook-name");name.id=section.id+"-current";heading.append(kicker,name);
    const controls=el("div","lookbook-nav");const prev=makeButton(ar?"→":"←","lookbook-arrow");prev.setAttribute("aria-label",copy.previous); const count=el("span","lookbook-count");count.setAttribute("aria-live","polite");const next=makeButton(ar?"←":"→","lookbook-arrow");next.setAttribute("aria-label",copy.next);controls.append(prev,count,next);head.append(heading,controls);
    const visual=el("div",options.player?"lookbook-player-stage":"lookbook-image-stage");
    const link=el("a","lookbook-image-link");link.target="_blank";link.rel="noopener";link.setAttribute("aria-labelledby",name.id);const img=el("img","lookbook-image");img.decoding="async";link.append(img);
    const horizontal=el("div","lookbook-rendition horizontal");const vertical=el("div","lookbook-rendition vertical");const hLabel=el("span","rendition-label",copy.horizontal);const vLabel=el("span","rendition-label",copy.vertical);const hImg=el("img","player-render-horizontal");const vImg=el("img","player-render-vertical");horizontal.append(hLabel,hImg);vertical.append(vLabel,vImg);if(options.player)visual.append(horizontal,vertical);else visual.append(link);
    const footer=el("div","lookbook-stage-footer");const caption=el("div","lookbook-caption");const desc=el("p","lookbook-description");const provenance=el("span","lookbook-provenance");caption.append(desc,provenance);const full=el("a","lookbook-full",copy.full+" ↗");full.target="_blank";full.rel="noopener";footer.append(caption,full);stage.append(head,visual,footer);wrap.append(stage,rail);
    const tabButtons=[];let group=0,index=0;let itemButtons=[];
    const select=(at,focus=false)=>{
      const items=groups[group].items;index=(at+items.length)%items.length;const item=items[index];name.textContent=item.title;name.setAttribute("dir","auto");count.textContent=format.format(index+1)+" / "+format.format(items.length);wrap.style.setProperty("--look-color",colorFor(item));
      if(options.player){hImg.src=item.img;hImg.alt=item.title+" · "+copy.horizontal;vertical.hidden=!item.vertical;if(item.vertical){vImg.src=item.vertical;vImg.alt=item.title+" · "+copy.vertical;}else vImg.removeAttribute("src");provenance.textContent=item.fixture==="new"?copy.fixture:copy.classicFixture;full.href=item.img;desc.textContent=item.description||"";}
      else{img.src=item.img;img.alt=item.alt;img.width=item.width;img.height=item.height;visual.classList.toggle("portrait",item.height>item.width);link.href=item.img;full.href=item.img;desc.textContent=item.description||"";provenance.textContent=copy.real;}
      itemButtons.forEach((b,i)=>{b.setAttribute("aria-pressed",String(i===index)); b.querySelector(".lookbook-choice-mark").textContent=i===index?"●":"·";});if(focus)itemButtons[index]?.focus({preventScroll:true});
      const b=itemButtons[index];if(b&&list.clientHeight>0){const box=b.getBoundingClientRect(),scroll=list.getBoundingClientRect();if(box.bottom>scroll.bottom)list.scrollTop+=box.bottom-scroll.bottom;else if(box.top<scroll.top)list.scrollTop-=scroll.top-box.top;if(box.right>scroll.right)list.scrollBy({left:box.right-scroll.right,behavior:"instant"});else if(box.left<scroll.left)list.scrollBy({left:box.left-scroll.left,behavior:"instant"});}
    };
    const changeGroup=(g)=>{group=g;const items=groups[group].items;list.replaceChildren();itemButtons=items.map((item,i)=>{const b=makeButton("","lookbook-choice");const thumb=el("span","lookbook-thumb");const mini=el("img");mini.src=item.img;mini.alt="";mini.loading="lazy";mini.decoding="async";thumb.append(mini);const lbl=el("span","lookbook-choice-name",item.title);lbl.setAttribute("dir","auto");const marker=el("span","lookbook-choice-mark", "·");marker.setAttribute("aria-hidden","true");b.append(thumb,lbl,marker);b.addEventListener("click",()=>select(i));list.append(b);return b;});tabButtons.forEach((b,i)=>b.setAttribute("aria-pressed",String(i===group)));const initial=options.initial&&g===0?items.findIndex(i=>i.slot===options.initial):-1;select(Math.max(0,initial));};
    groups.forEach((g,i)=>{if(groups.length===1)return;const b=makeButton(g.label,"lookbook-tab");b.addEventListener("click",()=>changeGroup(i));tabs.append(b);tabButtons.push(b);});if(groups.length===1)tabs.hidden=true;
    prev.addEventListener("click",()=>select(index-1));next.addEventListener("click",()=>select(index+1));
    list.addEventListener("keydown",e=>{if(["ArrowDown","ArrowRight","ArrowUp","ArrowLeft","Home","End"].includes(e.key)){e.preventDefault();const step=e.key==="ArrowDown"?1:e.key==="ArrowUp"?-1:e.key==="ArrowRight"?(ar?-1:1):(ar?1:-1);select(e.key==="Home"?0:e.key==="End"?groups[group].items.length-1:index+step,true);}});
    section.querySelector(".section-head").after(wrap);
    if(options.pending?.length){const pending=el("p","lookbook-pending");pending.append(el("span","",copy.pending+" "),document.createTextNode(options.pending.join(" · ")));wrap.after(pending);}
    section.classList.add("lookbook-ready");changeGroup(0);
  }
  document.querySelectorAll("[data-gallery]").forEach(section=>{
    const grid=section.querySelector("[data-gallery-grid]");if(!grid)return;
    const core=[...grid.querySelectorAll("figure")].map(figData), supplementary=[...section.querySelectorAll(".supplemental-gallery figure")].map(figData).filter(x=>x.img);
    const groups=[{label:section.id==="themes"?copy.appearance:copy.modes,items:core.filter(x=>x.img)}];if(supplementary.length)groups.push({label:copy.details,items:supplementary});
    showcase(section,groups,{initial:section.id==="themes"?"theme-05":"visualizer-02",pending:core.filter(x=>!x.img).map(x=>x.title)});
  });
  const p=document.querySelector("[data-player-lookbook]");if(p){
    const items=[...p.querySelectorAll("[data-player-style]")].map(figData).filter(x=>x.img);
    showcase(p,[{label:copy.newStyles,items:items.filter(x=>x.fixture==="new")},{label:copy.classic,items:items.filter(x=>x.fixture!=="new")}],{player:true,initial:"theme-chrome"});
  }
})();