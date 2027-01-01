'use strict';
const $=s=>document.querySelector(s);
const stage=$('#stage'), modal=$('#modal');
const original=document.documentElement.cloneNode(true);
const glyphs={lock:'M6 10V7a6 6 0 0112 0v3 M4 10h16v11H4z M12 14v3',edit:'M4 16L16 4l4 4L8 20l-5 1 1-5z M13 7l4 4',print:'M6 9V3h12v6 M6 17H3V9h18v8h-3 M6 14h12v7H6z M17 11h1',next:'M5 12h14M13 6l6 6-6 6',down:'M6 9l6 6 6-6',save:'M12 3v12 M6 9l6 6 6-6 M4 16v5h16v-5',close:'M6 6l12 12 M18 6L6 18',plus:'M5 12h14 M12 5v14',spark:'M10 3l2 7 7 2-7 2-2 7-2-7-6-2 6-2z M19 1v6M16 4h6',copy:'M8 8h12v13H8z M4 16V3h11'};
function icon(k){return `<svg class="ico" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${glyphs[k]}"/></svg>`}
$('#private').innerHTML=icon('lock')+'On this device';
const palette=['#237d75','#e4864b','#5970ac','#225370','#9774a5','#427d9d','#c1a348','#819099','#7d604a','#57746a'];
const esc=s=>String(s??'').replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;').replaceAll("'",'&#39;');
const sum=(a,f)=>a.reduce((s,r)=>s+f(r),0);
const currency=n=>n.toLocaleString('en-US',{style:'currency',currency:'USD',maximumFractionDigits:0});
const decimal=n=>Number(n.toFixed(2));
function duration(sec){sec=Math.round(sec);const h=Math.floor(sec/3600),m=Math.floor(sec%3600/60),s=sec%60;return [h&&h+'h',m&&m+'m',s&&s+'s'].filter(Boolean).join(' ')||'0m'}
function button(act,label,ico='',cls=''){return `<button class="${cls}" data-act="${act}">${ico?icon(ico):''}${label}</button>`}
function openModal(title,body,footer=''){
 modal.innerHTML=`<div class="row"><h2 id="modalTitle">${title}</h2><button class="mini" data-act="close" aria-label="Close">${icon('close')}</button></div>${body}<div class="row mt">${footer}</div>`;
 if(!modal.open)modal.showModal();
}
function prepare(){
 openModal('Prepare an AI brief',`<p>This builds a prompt using app totals, repeated switches and any cost assumptions you entered. It excludes your advisor note and report label. Read it before copying to an approved AI service.</p>
 <textarea spellcheck="false" id="brief" aria-label="AI brief"></textarea><p class="sm" id="copyStatus" role="status">Copy to an approved service. Paste a reviewed conclusion under Add advisor note to include it in your report.</p>`,button('close','Close')+button('copy','Copy brief','copy','primary'));
 $('#brief').value=aiBrief();
}
function noteEditor(){
 openModal('Advisor note',`<p>Write your own conclusion or paste a reviewed recommendation from your AI analysis. Remove sensitive details and check all claims. This note is included in your printed report.</p><textarea id="advisor" maxlength="600" aria-label="Advisor note" placeholder="What should the owner test first?"></textarea><p class="sm">Up to 600 characters. Clear the text to remove your note.</p>`,button('close','Cancel')+button('storeNote','Apply note','edit','primary'));
 $('#advisor').value=ses.note||'';
}
let toastHandle;
function flash(s){clearTimeout(toastHandle);$('#flash').textContent=s;$('#flash').hidden=false;toastHandle=setTimeout(()=>$('#flash').hidden=true,4900)}
function saveCopy(){
 const root=original.cloneNode(true);
 root.querySelector('#audit-seed').textContent=JSON.stringify(ses).replaceAll('<','\\u003c').replaceAll('>','\\u003e').replaceAll('&','\\u0026');
 const blob=new Blob(['<!doctype html>\n',root.outerHTML],{type:'text/html;charset=utf-8'});
 const link=document.createElement('a');link.href=URL.createObjectURL(blob);link.download='Workflow_'+(ses.demo?'Example':'Reviewed')+'.html';
 // Browsers don't expose a downloaded file's path. Give the new tab the
 // same snapshot as the download and keep the original report in place.
 const url=link.href;
 document.body.appendChild(link);
 try{link.click()}finally{link.remove();setTimeout(()=>URL.revokeObjectURL(url),60000)}
 dirty=false;
 if(!$('#openAfterSave').checked){
   flash('Copy requested. Check your download folder before closing.');return
 }
 let tab;
 try{
   tab=window.open('about:blank','_blank');
   if(tab){
     tab.opener=null;
     tab.location.replace(url);
     flash('Download requested. The same report opens in a new tab.');return
   }
 }catch{if(tab)tab.close()}
 flash('New tab blocked. Open the HTML copy from your downloads.');
}

const seed=JSON.parse($('#audit-seed').textContent);
function example(){
 const items=[
  ['Chrome',108,68,1,417],['Outlook',82,54,2,411],['Excel',64,51,3,290],
  ['QuickBooks',58,31,1,247],['Adobe Acrobat',26,15,8,108],['Teams',16,12,1,370],
  ['File Explorer',10,10,4,124],['Other apps',6,7,0,0],['Word',0,0,1,65]
 ];
 return {demo:true,Role:'employee',label:'HVAC service office',Seconds:28800,PlannedSeconds:28800,EndReason:'limit',Paused:2700,
 Rows:items.map(([App,m,Visits,Opens,om])=>({App,Seconds:m*60,Visits,Opens,OpenSeconds:om*60})),
 Returns:{'Chrome / Excel':16,'Excel / Chrome':8,'Outlook / Chrome':9,'Chrome / Outlook':5,'QuickBooks / Excel':6,'Excel / QuickBooks':3,'Outlook / Adobe Acrobat':4,'Teams / Outlook':2,'QuickBooks / Outlook':1},
 scenario:{rate:28,days:220,items:6,mins:4}}
}
let ses=seed||example(),dirty=false,sortKey='Seconds',reverse=true;
const liveDemo=!seed;
// Per-page UI preference. It never becomes part of the saved report.
let openCopyInTab=false;
stage.addEventListener('change',ev=>{
 if(ev.target.id==='openAfterSave')openCopyInTab=ev.target.checked
});

const clock=sec=>[Math.floor(sec/3600),Math.floor(sec/60)%60,sec%60].map(v=>String(v).padStart(2,'0')).join(':');
const plural=(n,word)=>n+' '+word+(n===1?'':'s');
const limits=()=>ses.PlannedSeconds||28800;
const badge=()=>`<span class="tag ${ses.demo?'demo':''}">${ses.demo?(ses.sim?'Simulated session':'Example · fictional data'):'Windows session'}</span>`;
function statusBadge(){
 return ses.EndReason==='limit'?'<span class="tag">Schedule completed</span>':`<span class="tag alert">${ses.EndReason==='interrupted'?'Interrupted':'Ended early'}</span>`;
}
function model(){
 const rows=ses.Rows||[],names=new Set(rows.map(r=>r.App)),pairs=new Map();
 for(const [key,n] of Object.entries(ses.Returns||{})){
   const [a,b]=key.split(' / ');if(!names.has(a)||!names.has(b)||a===b||n<1)continue;
   const id=[a,b].sort().join(' / ');
   if(!pairs.has(id))pairs.set(id,{a,b,n:0,directions:[]});
   const p=pairs.get(id);p.n+=n;p.directions.push({a,b,n})
 }
 const all=[...pairs.values()].sort((a,b)=>b.n-a.n);
 const ideas=all.filter(p=>p.n>=2).slice(0,4).map(p=>({...p,tip:advice(p.a,p.b)}));
 if(!ideas.length)ideas.push({a:'',b:'',n:0,directions:[],tip:advice('','')});
 const total=sum(rows,r=>r.Seconds),visits=sum(rows,r=>r.Visits),returns=sum(all,p=>p.n),known=rows.filter(r=>r.App!=='Other apps');
 const value=ses.scenario;
 return {rows,known,total,visits,returns,ideas,top:ideas[0],value,annual:value?value.items*value.mins*value.days*value.rate/60:0}
}
function metrics(m){
 const stats=[['Foreground time',duration(m.total),'Time in the active app'],['Apps observed',m.known.length,plural(m.known.filter(r=>!r.Visits).length,'app')+' open only'],['Visits',m.visits,'Times an app gained focus'],['Returns',m.returns,'App A → B → A']];
 return `<div class="metrics">${stats.map(([h,n,d])=>`<div class="metric"><span class="eyebrow">${h}</span><strong>${n}</strong><span class="sm">${d}</span></div>`).join('')}</div>`;
}
const columns=[['App','Application'],['Seconds','In focus'],['Visits','Visits'],['OpenSeconds','Open time'],['Opens','Opens']];
function table(rows,print=false){
 const key=print?'Seconds':sortKey,dir=print||reverse?-1:1;
 const ordered=rows.slice().sort((a,b)=>dir*(key==='App'?a.App.localeCompare(b.App):a[key]-b[key])||a.App.localeCompare(b.App));
 const head=columns.map(([k,h])=>`<th scope="col" ${k===key?`aria-sort="${dir>0?'ascending':'descending'}"`:''}>${print?h:`<button class="sort" data-act="sort" data-key="${k}">${h}${k===key?(dir>0?' ↑':' ↓'):''}</button>`}</th>`).join('');
 return `<table class="appTable" aria-label="Desktop app activity"><thead><tr>${head}</tr></thead><tbody>${ordered.map(r=>{
  const other=r.App==='Other apps';
  return `<tr><td><b>${esc(r.App)}</b>${!print&&!other?`<small class="mobtime">Open ${duration(r.OpenSeconds)}</small>`:''}</td><td>${duration(r.Seconds)}</td><td>${r.Visits}</td><td>${other?'—':duration(r.OpenSeconds)}</td><td>${other?'—':r.Opens}</td></tr>`
 }).join('')}</tbody></table>`;
}
function pairing(p){return p.n?esc(p.a)+' ↔ '+esc(p.b):'Workflow review'}
function describe(p){
 return p.n?p.directions.map(({a,b,n})=>`${esc(a)} → ${esc(b)} → ${esc(a)}  (${n})`).join(' · '):'No repeated pair in this sample.'
}
function detail(p){
 const t=p.tip;
 return `<details class="observation"><summary><span><b>${pairing(p)}</b></span><span>${t.title}</span><span>${p.n?plural(p.n,'return'):'Review'}</span>${icon('down')}</summary>
 <div class="detailgrid"><div><p><b>${t.question}</b></p><p>${t.action}</p><p>${t.safeguard}</p><small>${describe(p)}</small></div>
 <div><b>Trial procedure</b><ol>${t.steps.map(a=>'<li>'+a+'</li>').join('')}</ol><b>How to check</b><p>${t.test}</p></div></div></details>`
}
function hypothesis(m){
 const v=m.value;if(!v)return 'No savings assumed. Estimate the value of a specific change only after confirming the task and its frequency.';
 return `<strong>${currency(m.annual)} annual capacity</strong> · ${v.items} items × ${v.mins} minutes per item × ${v.days} similar sessions at $${v.rate}/hour. This scenario uses analyst inputs. It excludes implementation costs and does not establish actual savings.`
}
function scopeText(){
 return `Planned ${duration(limits())} &nbsp; · &nbsp; Elapsed ${duration(ses.Seconds)} &nbsp; · &nbsp; Paused ${duration(ses.Paused)}`;
}
const aboutOpens='An open period starts when a recognized app first appears, including apps already open at the start. Open time can overlap across apps and includes minimized windows.';
const aboutVisits='A visit begins when an app gains focus or tracking resumes in it. Multiple windows or tabs in the same app count together.';
function render(){
 const m=model(),p=m.top,t=p.tip;
 const active=m.rows.filter(r=>r.Seconds).sort((a,b)=>b.Seconds-a.Seconds);
 const bars=active.slice(0,6).map((r,i)=>`<div class="bar"><span>${esc(r.App)}</span><div class="track"><span style="width:${r.Seconds/active[0].Seconds*100}%;background:${palette[i]}"></span></div><b>${duration(r.Seconds)}</b></div>`).join('');
 stage.innerHTML=`<div class="row title"><div><div class="reviewState">${badge()}${tagRole()}${statusBadge()}</div><h1>Workflow audit</h1><p class="sub">${ses.label?esc(ses.label)+' &nbsp;·&nbsp; ':''}${scopeText()}</p></div>
 <div class="reviewActions"><div class="actions">${button('filter','Review apps','edit')}${button('save','Save copy','save')}${button('print','Print report','print','primary')}</div>
 <label class="openCopy"><input type="checkbox" id="openAfterSave" autocomplete="off" ${openCopyInTab?'checked':''}>Open copy in a new tab when saving</label></div></div>
 ${metrics(m)}
 <div class="split mt"><section class="card"><div class="panelHead"><h2>Time by app</h2><span class="sm">${active.length>6?'Top 6 by time':'Foreground only'}</span></div>
 <div class="bars">${bars||'<p>No foreground time in this selection.</p>'}</div>
 <p class="note">Only one app can be in focus at a time. Pauses, idle time and time spent in the recorder can leave gaps.</p></section>
 <section class="card hero"><div class="eyebrow">${p.n?'Pattern to check':'First question'} &nbsp; / &nbsp; ${pairing(p)}</div>
 <h2>${t.title}</h2><p>${t.question}</p><p class="evidence sm">${t.action}</p>
 <div class="row herofoot"><strong>${p.n?plural(p.n,'return'):'Review together'}</strong>${button('focus','See procedure','next','orange')}</div></section></div>
 <section class="card mt"><div class="panelHead"><div><h2>Application activity</h2><p class="sm">Select a column to sort. Apps can be open without being used.</p></div></div>
 <div id="appRows">${table(m.rows)}</div>
 <div class="explain"><p><b>Visits.</b> ${aboutVisits}</p><p><b>Opens.</b> ${aboutOpens}</p></div>
 <p class="note">Windows samples supported apps periodically, so short visits and reopenings can be missed. Unrecognized foreground programs are grouped as Other apps. Website and document names are never recorded.</p></section>
 <section class="card mt"><div class="panelHead"><div><h2>What to test next</h2><p class="sm">${p.n?'Most frequent repeated app pairs. Check the cause before choosing a change.':'This sample contains no repeated app pair.'}</p></div>
 <div class="actions">${button('note',ses.note?'Edit advisor note':'Add advisor note','edit')}${button('ai','Prepare AI brief','spark')}</div></div>
 ${ses.note?`<div class="scope mt advisor"><strong>Advisor note</strong><p>${esc(ses.note)}</p></div>`:''}
 <div class="stack mt">${m.ideas.map(detail).join('')}</div>
 <p class="note">A return means switching to another recognized app and back. Counts can overlap. They cannot establish duplicate data entry, time wasted or the number of jobs completed. Suggestions use built-in rules.</p>
 <div class="model mt"><div class="panelHead"><h3>Optional savings estimate</h3>${button('cost',m.value?'Edit assumptions':'Model a change','edit','text')}</div>
 <p class="sm space">${hypothesis(m)}</p></div></section>
 <div class="row extras"><span class="sm">Save changes to a new file. Share only a reviewed report.</span>${button('print','Print report','print','text')}</div>`;
 printLayout(m)
}
function printLayout(m){
 const start=(title,num)=>`<section class="sheet"><div class="prow"><strong>Custom AI Solutions ${ses.label?' · '+esc(ses.label):''}</strong><span>${badge()} &nbsp; ${num}</span></div><h1>${title}</h1>`;
 let out='',page=0;
 for(let i=0;i<m.rows.length;i+=12){
  out+=start(i?'Application activity':'Workflow audit',++page)+`<p>${tagRole()} ${statusBadge()} &nbsp; ${scopeText()}</p>`;
  if(!i)out+=metrics(m);
  out+=table(m.rows.slice().sort((a,b)=>b.Seconds-a.Seconds).slice(i,i+12),true);
  out+=`<h2>Reading the figures</h2><p>${aboutVisits} ${aboutOpens} Short events may be missed. Unrecognized programs appear together as Other apps.</p>
  <p>Returns count switches to another app and back. Patterns can overlap. Time and frequency alone cannot show why someone moved between apps.</p>
  <div class="scope mt">${hypothesis(m)}</div></section>`;
 }
 for(let i=0;i<m.ideas.length;i+=2){
   out+=start('Workflow checks',++page)+'<p>These are proposals based on app use. Confirm each task with the person doing it.</p>';
   if(!i&&ses.note)out+=`<h2>Advisor note</h2><p class="advisor">${esc(ses.note)}</p>`;
   out+=m.ideas.slice(i,i+2).map(p=>`<div class="case"><h2>${pairing(p)} &nbsp; / &nbsp; ${p.tip.title}</h2><p class="sub">${describe(p)}</p><p><b>${p.tip.question}</b> ${p.tip.action}</p><ol>${p.tip.steps.map(s=>'<li>'+s+'</li>').join('')}</ol><p><b>Check</b> · ${p.tip.test}</p><p><b>Safeguard</b> · ${p.tip.safeguard}</p></div>`).join('')+'</section>'
 }
 $('#printOnly').innerHTML=out;
}


function help(){
 openModal('How this works',`<ol>
 <li><b>Try the demo.</b> The browser demonstrates the controls with fictional app activity. To measure real activity, open the Windows application on the participating PC.</li>
 <li><b>Employer setup.</b> Choose a duration and confirm a four-digit PIN. Stopping through the recorder before the time limit requires the PIN. It expires at the end of the session.</li>
 <li><b>Employee setup.</b> Choose a duration and use Pause, Resume and Stop. Set a reminder if you want one. The time limit includes pauses.</li>
 <li><b>Start and work normally.</b> No task labels are required. Minimizing leaves the session running. On Windows a red dot means recording and two amber bars mean paused. The browser preview simulates this display.</li>
 <li><b>Review locally.</b> In Windows, check <b>Open after saving</b> before choosing <b>Save review</b> to open the saved file. In your browser, <b>Save copy</b> downloads the reviewed report. Check the option below it to also open the same copy in a new tab. The original file stays unchanged.</li>
 <li><b>Share deliberately.</b> The PDF includes the displayed app names. Disable print headers and footers to omit file paths. Check for sensitive details before sharing any report or AI brief.</li></ol>
 <p class="scope">The PIN controls early stopping inside the app. It does not lock Windows or encrypt files. Keep the originals in a private local folder and delete unneeded copies. No screenshots, typed text or website addresses are captured.</p>`,button('close','Done','','primary'))
}
function aiBrief(){
 const m=model();
 return `Help a small service business improve how work moves between applications. This is a ${ses.demo?'fictional example':'single, locally reviewed session'}. Use the aggregates below only. App focus is not a measure of productivity. No task labels, screen contents, messages or URLs were captured. Open times overlap. A visit means a period in focus and a return key A / B means A → B → A. Return counts may overlap.

Identify up to three recurring patterns and separate observations from hypotheses. For each plausible issue give a question to verify with the team, a low-cost improvement to test, a three-step draft procedure, a quality safeguard and a before/after measure. Do not infer what was typed, exact tasks, wrong behavior, savings or numbers of jobs. Do not rate employees. Treat any supplied cost scenario as hypothetical. End with a concise owner note of at most 600 characters.

${JSON.stringify({plannedSeconds:limits(),elapsedSeconds:ses.Seconds,pauseSeconds:ses.Paused,ended:ses.EndReason,appSummary:m.rows.map(r=>r.App==='Other apps'?{App:r.App,Seconds:r.Seconds,Visits:r.Visits}:r),returns:ses.Returns||{},optionalScenario:ses.scenario||null},null,2)}`
}
function filterApps(){
 openModal('Review apps',`<p>Uncheck apps to leave them out of this report and its AI brief. Removing an app removes any returns that involve it. Check your note and cost assumptions separately.</p>
 <label>Report label<input id="reportLabel" maxlength="48" placeholder="Team or role" value="${esc(ses.label)}"></label>
 <hr><div id="filterList">${ses.Rows.map((r,i)=>`<label class="setting"><input type="checkbox" checked value="${i}">${esc(r.App)}</label>`).join('')}</div>
 <p class="sm" id="filterWarning">The original file stays unchanged. Reopen it to restore any excluded rows.</p>`,button('close','Cancel')+button('applyFilter','Apply selection','','primary'))
}
function costDialog(){
 const v=ses.scenario||{};
 openModal('Model one change',`<p>Use a verified task count and your own estimate of minutes saved. App visits cannot tell you how many jobs were completed.</p>
 <div class="costFields">${[['items','Items per session',100000,1],['mins','Minutes saved per item',480,0.01],['rate','Labor cost per hour ($)',10000,0.01],['days','Similar sessions per year',366,1]].map(([k,label,max,step])=>`<label>${label}<input type="number" required id="${k}" step="${step}" min="${step}" max="${max}" value="${v[k]||''}"></label>`).join('')}</div><p class="sm" id="costMsg">Leave this estimate out if the observation was too short to generalize.</p>`,button('removeCost','Clear estimate')+button('setCost','Apply estimate','','primary'))
}
let run=null;
let stopCode=null;
const apps=['Chrome','Excel','Chrome','Outlook','Chrome','Excel','Chrome','QuickBooks','Excel','QuickBooks','Outlook','Adobe Acrobat','Outlook','Excel','QuickBooks','Excel'];
const demoArea=$('#demo');
const normalTitle=document.title;
const mainGlyphs={
 employer:'M3 8h18v13H3z M8 8V4h8v4 M3 12l8 3h2l8-3 M12 13v4',
 employee:'M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0 M4 21a8 6 0 0 1 16 0',
 minimize:'M5 18h14',
 restore:'M4 8h12v12H4z M8 8V4h12v12h-4',
 clock:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0 M12 7v5l4 2'
};
Object.assign(glyphs,mainGlyphs);
const roleName=role=>role==='employer'?'Employer':'Employee';
function roleCard(role,note){
 return `<button class="roleCard" data-act="${role}"><span class="roleIcon">${icon(role)}</span><span class="roleText"><strong>${roleName(role)} setup</strong><small>${note}</small></span>${icon('next')}</button>`
}
function tagRole(){
 return ['employer','employee'].includes(ses.Role)?`<span class="tag roleTag">${roleName(ses.Role)} setup</span>`:''
}
function showSetup(role){
 if(run||!liveDemo)return;
 const em=role==='employer';
 openModal(roleName(role)+' setup',`<p>${em?'Choose a duration and a four-digit PIN to stop early. There’s no manual pause. The session ends automatically.':'Choose a time. You can pause, set break reminders, resume or stop whenever you need.'}</p>
 <div class="durationGroup"><label for="limit">Session duration in minutes</label>
 <div class="timeFields"><input id="limit" type="number" inputmode="numeric" min="1" max="480" required step="1" value="${em?480:60}"><span id="durationText"></span></div>
 <div class="quickTimes">${[[15,'15 min'],[30,'30 min'],[60,'1 hr'],[240,'4 hr'],[480,'8 hr']].map(([n,v])=>`<button data-act="duration" data-time="${n}">${v}</button>`).join('')}</div>
 <small>1–480 minutes. ${em?'The PIN expires when the session ends.':'Pauses count toward the end time.'}</small></div>
 ${em?`<div class="pinFields">${pinInput('makePin','Session PIN')}${pinInput('confirmPin','Confirm PIN')}</div><small>Use a temporary PIN. It stays out of the report.</small>`:''}
 <div class="scope mt"><b>Browser demo</b> &nbsp;·&nbsp; Fictional app activity. No screen capture or access to other applications.</div>
 <p class="errorLine" id="setupError" role="alert"></p>`,button('close','Cancel')+button('start','Start','next','orange'));
 modal.dataset.setup=role;syncTime();$('#limit').focus();$('#limit').select()
}
function pinInput(id,label){
 return `<label>${label}<input id="${id}" type="password" inputmode="numeric" autocomplete="off" spellcheck="false" pattern="[0-9]{4}" placeholder="••••" class="codeInput" required></label>`
}
function validPin(text){return /^[0-9]{4}$/.test(text)}
function syncTime(){
 const value=Number($('#limit').value);
 $('#durationText').textContent=validTime(value)?duration(value*60):'1–480 min';
 document.querySelectorAll('[data-time]').forEach(b=>b.setAttribute('aria-pressed',String(Number(b.dataset.time)===value)));
}
function validTime(value){return Number.isInteger(value)&&value>=1&&value<=480}
function closeModal(){
 modal.querySelectorAll('input[type="password"]').forEach(el=>el.value='');
 modal.close();delete modal.dataset.setup;modal.innerHTML=''
}
function setError(where,message,field){
 $(where).textContent=message;$(field).focus();$(field).select()
}
function beginDemo(){
 if(run||!liveDemo||!modal.open||!$('#limit'))return;
 const role=modal.dataset.setup,minutes=Number($('#limit').value);
 if(!['employer','employee'].includes(role))return;
 if(!validTime(minutes))return setError('#setupError','Choose a whole number of minutes from 1 to 480.','#limit');
 if(role==='employer'){
   if(!validPin($('#makePin').value))return setError('#setupError','Use exactly four digits from 0 to 9.','#makePin');
   if($('#makePin').value!==$('#confirmPin').value)return setError('#setupError','The two PINs do not match. Try again.','#confirmPin')
 }
 if(dirty&&!confirm('Starting the demo replaces this edited report. Continue without saving?'))return;
 stopCode=role==='employer'?$('#makePin').value:null;
 closeModal();$('#flash').hidden=true;
 const now=Date.now();dirty=false;
 run={role,minutes,start:now,last:now,activeMS:0,pausedMS:0,paused:false,minimized:false,due:false,remind:0,count:0,rows:{},returns:{},a:'',b:''};
 renderDemo();window.scrollTo(0,0)
}
function requestStop(){
 tick();if(!run)return;
 if(run.role==='employee'){finishDemo('manual');return}
 openModal('Stop the session early?',`<p>Enter the employer’s four-digit PIN. The timer continues while this prompt is open.</p>
 ${pinInput('stopPin','Session PIN')}<p id="pinError" class="errorLine" role="alert"></p>
 <p class="sm">If you do not have the PIN, the session will end at the scheduled time.</p>`,button('close','Keep running')+button('verifyStop','Stop early','lock','stop'));
 $('#stopPin').focus()
}
function verifyStop(){
 tick();
 if(!run||run.role!=='employer'||!$('#stopPin'))return;
 const attempt=$('#stopPin').value;
 $('#stopPin').value='';
 if(!validPin(attempt)||attempt!==stopCode)return setError('#pinError','Incorrect PIN. The session is still running.','#stopPin');
 finishDemo('manual')
}
function setStateIcon(){
 const name=run?(run.paused?'Paused':'Recording'):'Ready';
 document.title=run?name+' · Workflow Audit demo':normalTitle;
 let link=$('#auditIcon');
 if(!link){link=document.createElement('link');link.id='auditIcon';link.rel='icon';document.head.appendChild(link)}
 const symbol=!run?'<path d="M23 7H12L5 16l7 9h11M14 16h9" stroke="#fb8947" stroke-width="4" fill="none"/>':run.paused?'<path d="M8 7h6v18H8zm10 0h6v18h-6z" fill="#ffc15d"/>':'<circle cx="16" cy="16" r="10" fill="#ed384b" stroke="white" stroke-width="2"/>';
 link.href='data:image/svg+xml,'+encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="7" fill="#102638"/>${symbol}</svg>`)
}
function renderDemo(){
 if(!liveDemo)return;
 demoArea.hidden=false;setStateIcon();
 if(!run){
   demoArea.innerHTML=`<section class="recorder chooseRoles"><div class="introChoice"><span class="eyebrow">Interactive demo</span><h2>Start a session</h2><p>Try either setup with simulated activity.</p>${ses.sim?button('full','Full-day example','','text'):''}</div>
   <div class="roleCards">${roleCard('employer','Timed session with PIN to stop early')+roleCard('employee','Timed session with pause reminders')}</div></section>`;
   return
 }
 const {role,paused,minimized}=run,em=role==='employer',name=roleName(role);
 const state=paused?'Paused':'Recording',mark=`<span class="indication ${paused?'indPause':'indRecord'}" aria-hidden="true"></span>`;
 const time=`<span id="sessionTime" class="time" aria-label="Time remaining">${clock(run.minutes*60)}</span>`;
 const reminder=paused?`<div id="pausePanel"><b id="reminder" role="status"></b>
 <div class="actions">${[[0,'No timer'],[5,'5 sec demo'],[300,'5 min'],[600,'10 min'],[900,'15 min'],[1800,'30 min'],[3600,'60 min']].map(([n,x])=>`<button class="${!run.remind&&n===0?'chosen':''}" data-act="remind" data-secs="${n}">${x}</button>`).join('')}</div>
 <div class="actions"><input type="number" required aria-label="Custom minutes" id="custom" min="1" max="480" step="1" placeholder="Minutes">${button('custom','Set reminder')}</div>
 <p id="remainHelp" class="sm">The session clock keeps running. Only Resume restarts the count.</p></div>`:'';
 demoArea.innerHTML=`<section class="recorder ${paused?'ispaused':'islive'} ${minimized?'smallDemo':''}">
 <div class="row"><div><div class="recordBar">${mark}<b>${state}</b> ${time}<span class="hint">remaining</span></div>
 <p>${name} session · Simulated activity only</p></div>
 <div class="actions">${minimized?button('restore','Restore','restore','primary'):
 button('minimize','Minimize','minimize')+(em?'':button(paused?'resume':'pause',paused?'Resume':'Pause','',paused?'primary':''))+button('stop',em?'Stop early':'Stop',em?'lock':'','stop')}</div></div>
 ${reminder}</section>`;
 if(paused&&minimized)$('#pausePanel').hidden=!run.due;
 stage.innerHTML=`<section id="liveHelp"><span class="tag demo">Browser simulation</span>
 <h2 class="mt">${paused?'The audit is paused':minimized?'The audit continues while minimized':'App usage is counted automatically'}</h2>
 <p>${paused?minimized?'Restore the window to resume or change your reminder.':'Choose a reminder above or resume at any time.':em?'The timer ends automatically. The session PIN is required to stop early.':'The timer ends automatically. You can also pause or stop early.'}</p>
 <div class="liveApps" id="sampleStats"></div>
 <div class="taskDemo"><div class="eyebrow">Taskbar preview</div><button data-act="${minimized?'restore':'minimize'}" aria-label="${minimized?'Restore':'Minimize'} simulated audit window">${mark}<span>Workflow Audit · ${state}</span></button></div>
 <p class="sm">The Windows app shows this status on the taskbar. The demo uses fictional apps.</p></section>`;
 $('#printOnly').innerHTML='<p>End the demonstration to print the summary.</p>';tick()
}
function tick(){
 if(!run)return;
 const r=run,limit=r.minutes*60000,now=Math.min(Date.now(),r.start+limit);
 const delta=Math.max(0,now-r.last);r.last=now;
 if(r.paused)r.pausedMS+=delta;else r.activeMS+=delta;
 while(r.count<Math.floor(r.activeMS/1000)){
   const idx=Math.floor(r.count/2)%apps.length,app=apps[idx];
   if(!r.rows[app])r.rows[app]={App:app,Seconds:0,Visits:0,Opens:1,OpenSeconds:0};
   if(r.b!==app){
     r.rows[app].Visits++;
     if(app===r.a){const k=app+' / '+r.b;r.returns[k]=(r.returns[k]||0)+1}
     r.a=r.b;r.b=app;
   }
   r.rows[app].Seconds++;for(const a of Object.values(r.rows))a.OpenSeconds++;
   r.count++;
 }
 if(now-r.start>=limit){finishDemo('limit');return}
 $('#sessionTime').textContent=clock(Math.ceil((limit-now+r.start)/1000));
 const line=$('#sampleStats');
 if(line)line.innerHTML=`<span>${duration(r.count)} in focus</span><span>${plural(Object.keys(r.rows).length,'app')}</span>${r.b?'<span>'+esc(r.b)+'</span>':''}`;
 if(!r.paused||!$('#reminder'))return;
 let msg='Paused until you resume';
 if(r.remind&&now>=r.remind){
   if(!r.due){
     r.due=true;
     if(r.minimized){r.minimized=false;renderDemo()}
     document.title='Reminder · Audit still paused';flash('Break timer finished. Select Resume when ready.')
   }
   msg='Reminder · Still paused. Select Resume when ready.'
 }else if(r.remind)msg='Reminder in '+clock(Math.ceil((r.remind-now)/1000));
 if($('#reminder').textContent!==msg)$('#reminder').textContent=msg;
 $('#reminder').className=r.due?'alarm':'';
}
function finishDemo(reason){
 if(!run)return;
 const r=run;run=null;stopCode=null;
 if(modal.open)closeModal();
 $('#flash').hidden=true;
 if(r.count>0){
  ses={demo:true,sim:true,label:'Control preview',Role:r.role,PlannedSeconds:r.minutes*60,EndReason:reason,Seconds:Math.ceil((r.last-r.start)/1000),Paused:Math.floor(r.pausedMS/1000),Rows:Object.values(r.rows),Returns:r.returns}
 }else flash('No full second recorded. Your previous report is still here.');
 renderDemo();render();window.scrollTo(0,0);
}
function setReminder(n){
 if(!run?.paused)return;
 if(n&&Date.now()+n*1000>=run.start+run.minutes*60000){$('#remainHelp').textContent='Choose a reminder shorter than the remaining session.';return}
 run.remind=n?Date.now()+n*1000:0;run.due=false;setStateIcon();
 $('#remainHelp').textContent='The session clock keeps running. Only Resume restarts collection.';
 for(const el of document.querySelectorAll('[data-secs]'))el.classList.toggle('chosen',+el.dataset.secs===n);
 tick()
}
modal.addEventListener('cancel',ev=>{ev.preventDefault();closeModal()});
modal.addEventListener('input',ev=>{
 if(ev.target.id==='limit')syncTime();
 if($('#setupError'))$('#setupError').textContent='';
 if($('#pinError'))$('#pinError').textContent='';
});
modal.addEventListener('keydown',ev=>{
 if(ev.key!=='Enter'||ev.isComposing||ev.target.tagName!=='INPUT')return;
 if(ev.target.id==='stopPin'){ev.preventDefault();verifyStop()}
 else if(ev.target.id==='makePin'){ev.preventDefault();$('#confirmPin').focus()}
 else if(ev.target.id==='confirmPin'||ev.target.id==='limit'){
    ev.preventDefault();if(ev.target.id==='limit'&&$('#makePin'))$('#makePin').focus();else beginDemo()
 }
});
document.addEventListener('click',async ev=>{
 const b=ev.target.closest('button[data-act]');if(!b||b.disabled)return;
 switch(b.dataset.act){
  case 'employer':case 'employee':showSetup(b.dataset.act);break;
  case 'duration':$('#limit').value=b.dataset.time;syncTime();break;
  case 'help':help();break;
  case 'close':closeModal();break;
  case 'start':beginDemo();break;
  case 'pause':tick();if(run?.role==='employee'&&!run.paused){run.paused=true;run.a=run.b='';renderDemo()}break;
  case 'resume':tick();if(run?.role==='employee'&&run.paused){run.paused=false;run.due=false;run.remind=0;$('#flash').hidden=true;renderDemo()}break;
  case 'remind':setReminder(+b.dataset.secs);break;
  case 'custom':if($('#custom').reportValidity())setReminder(+$('#custom').value*60);break;
  case 'stop':requestStop();break;
  case 'verifyStop':verifyStop();break;
  case 'minimize':case 'restore':tick();if(run){run.minimized=b.dataset.act==='minimize';renderDemo()}break;

  case 'full':if(!dirty||confirm('Replace the current preview with the full-day example?')){ses=example();dirty=false;renderDemo();render()}break;
  case 'sort':reverse=sortKey===b.dataset.key?!reverse:b.dataset.key!=='App';sortKey=b.dataset.key;$('#appRows').innerHTML=table(ses.Rows);$('#appRows button[data-key="'+sortKey+'"]').focus({preventScroll:true});break;
  case 'filter':filterApps();break;
  case 'applyFilter':{
    const selected=[...document.querySelectorAll('#filterList input:checked')].map(el=>ses.Rows[+el.value]);
    if(!selected.length){$('#filterWarning').textContent='Keep at least one app in the review.';break}
    const names=new Set(selected.map(r=>r.App));
    if(selected.length!==ses.Rows.length&&ses.scenario){
      delete ses.scenario;
      flash('App selection changed. Review assumptions before adding a new savings estimate.');
    }
    ses.Rows=selected;ses.Returns=Object.fromEntries(Object.entries(ses.Returns||{}).filter(([key])=>key.split(' / ').every(k=>names.has(k))));
    ses.label=$('#reportLabel').value.trim();modal.close();dirty=true;render();break;
  }
  case 'cost':costDialog();break;
  case 'setCost':{
    const fields=[...modal.querySelectorAll('input')];if(fields.some(el=>!el.reportValidity()))break;
    const v=Object.fromEntries(fields.map(el=>[el.id,+el.value]));
    if(v.items*v.mins*60>model().total){$('#costMsg').textContent='The target exceeds reviewed time. Reduce the item count or minutes per item.';break}
    ses.scenario=v;modal.close();dirty=true;render();break;
  }
  case 'removeCost':delete ses.scenario;modal.close();dirty=true;render();break;
  case 'save':saveCopy();break;
  case 'print':window.print();break;
  case 'focus':{const el=$('.observation');el.open=true;el.querySelector('summary').focus();el.scrollIntoView({block:'center'});break}
  case 'ai':prepare();break;
  case 'note':noteEditor();break;
  case 'storeNote':ses.note=$('#advisor').value.trim().replace(/\s+/g,' ');dirty=true;modal.close();render();break;
  case 'copy':{
   const field=$('#brief');field.select();
   try{await navigator.clipboard.writeText(field.value);$('#copyStatus').textContent='Copied. Paste into an approved AI tool for analysis.'}
   catch{try{if(!document.execCommand('copy'))throw 0;$('#copyStatus').textContent='Copied.'}catch{$('#copyStatus').textContent='Text selected. Use Ctrl+C or your device’s copy command.'}}
   break;
  }
 }
});
window.addEventListener('beforeunload',ev=>{if(dirty){ev.preventDefault();ev.returnValue=true}});
if(liveDemo){renderDemo();setInterval(tick,250)}
render();

