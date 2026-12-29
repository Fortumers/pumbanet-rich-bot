"use strict";
const views={
profile:'<img class="dashboard" src="assets/dashboard.png" width="1280" height="590" alt="Демонстрационная карточка подписчика Pumba.NET">',
subs:'<div class="demo-title">Ваши подписки · 02</div><div class="demo-list"><div class="demo-row"><div><strong>Саванна · №101</strong><small>@demo · без срока действия</small></div><b>Бессрочно</b></div><div class="demo-row"><div><strong>Клык · №102</strong><small>@demo · отдельная подписка</small></div><b>24 дня</b></div></div><p class="demo-warning">У каждой подписки отдельный идентификатор. Данные вымышлены.</p>',
plans:'<div class="demo-title">Каталог тарифов</div><div class="demo-list"><div class="demo-row"><div><strong>Тариф A</strong><small>Пробный доступ по условиям панели</small></div><b>Пробный</b></div><div class="demo-row"><div><strong>Тариф B</strong><small>Подписка на месяц</small></div><b>Месяц</b></div><div class="demo-row"><div><strong>Тариф C</strong><small>Подписка на несколько устройств</small></div><b>Доступ</b></div></div><p class="demo-warning">Примеры; настоящие цены и лимиты задаёт администратор Mikan.</p>',
connect:'<div class="demo-title">Подключение VPN</div><div class="demo-list"><div class="demo-row"><div><strong>1. Выберите подписку</strong><small>Номер и название помогают различить доступы.</small></div><b>№102</b></div><div class="demo-row"><div><strong>2. Откройте настройки</strong><small>Получите ссылку или QR-код в своём боте.</small></div><b>Ссылка</b></div><div class="demo-row"><div><strong>3. Добавьте в клиент</strong><small>Следуйте инструкции VPN-приложения.</small></div><b>Готово</b></div></div><p class="demo-warning">Здесь нет действующих VPN-ключей или подключения.</p>'};
const buttons=[...document.querySelectorAll(".demo-btn")];
const preview=document.getElementById("demo-content");
function setView(key,animate=true){if(!Object.hasOwn(views,key))return;buttons.forEach(b=>{const active=b.dataset.view===key;b.classList.toggle("active",active);b.setAttribute("aria-pressed",String(active));});preview.classList.remove("demo-enter");preview.innerHTML=views[key];if(animate)requestAnimationFrame(()=>preview.classList.add("demo-enter"));}
buttons.forEach(button=>button.addEventListener("click",()=>setView(button.dataset.view)));
document.querySelectorAll("[data-jump-view]").forEach(button=>button.addEventListener("click",()=>{setView(button.dataset.jumpView);document.getElementById("demo").scrollIntoView({behavior:document.documentElement.classList.contains("motion-off")?"instant":"smooth",block:"start"});}));

const copy=document.getElementById("copy");
copy.addEventListener("click",async()=>{const source=document.getElementById("source"),status=document.getElementById("copy-status");try{await navigator.clipboard.writeText(source.textContent.trim());copy.textContent="Скопировано";status.textContent="Адрес скопирован. Вставьте его в Mikan.";setTimeout(()=>copy.textContent="Копировать",2200);}catch{const range=document.createRange();range.selectNodeContents(source);const sel=window.getSelection();sel.removeAllRanges();sel.addRange(range);status.textContent="Адрес выделен. Скопируйте его с помощью меню браузера.";}});

/* Motion & interaction — v2. Local visual preferences only, no analytics. */
const root=document.documentElement;
const reduced=matchMedia("(prefers-reduced-motion: reduce)");
const motionToggle=document.getElementById("motion-toggle"),motionLabel=document.getElementById("motion-label");
let manualOff=false;
try{manualOff=localStorage.getItem("pumba-motion")==="off";}catch{}
const motionIsOff=()=>manualOff||reduced.matches;
const canvas=document.getElementById("signal-field"),hero=document.querySelector(".hero"),heroVisual=document.querySelector(".hero-visual");
const ctx=canvas?.getContext("2d");let raf=0,last=0,heroVisible=true,w=0,h=0,points=[];
function sizeField(){if(!ctx)return;const rect=canvas.getBoundingClientRect();w=Math.round(rect.width);h=Math.round(rect.height);if(!w||!h)return;const dpr=Math.min(window.devicePixelRatio||1,1.5);canvas.width=Math.round(w*dpr);canvas.height=Math.round(h*dpr);ctx.setTransform(dpr,0,0,dpr,0,0);const count=w<680?24:48;points=Array.from({length:count},(_,i)=>({x:Math.random()*w,y:Math.random()*h,vx:(Math.random()-.5)*.24,vy:(Math.random()-.5)*.2,size:.8+Math.random()*1.7,phase:Math.random()*Math.PI*2,gold:i%11===0}));}
function stopField(){if(raf)cancelAnimationFrame(raf);raf=0;last=0;}
function startField(){if(!ctx||raf||motionIsOff()||!heroVisible||document.hidden)return;if(!w||!h)sizeField();if(!w||!h)return;raf=requestAnimationFrame(draw);}
function draw(time){raf=0;if(motionIsOff()||!heroVisible||document.hidden){last=0;return;}if(time-last<32){raf=requestAnimationFrame(draw);return;}const dt=Math.min(2.2,(time-last)/16.7||1);last=time;ctx.clearRect(0,0,w,h);for(let i=0;i<points.length;i++){const p=points[i];p.x=(p.x+p.vx*dt+w)%w;p.y=(p.y+p.vy*dt+h)%h;for(let j=i+1;j<points.length;j++){const q=points[j],dx=p.x-q.x,dy=p.y-q.y,d2=dx*dx+dy*dy;if(d2<120*120){ctx.strokeStyle="rgba(111,223,164,"+(0.13*(1-Math.sqrt(d2)/120))+")";ctx.lineWidth=.65;ctx.beginPath();ctx.moveTo(p.x,p.y);ctx.lineTo(q.x,q.y);ctx.stroke();}}const alpha=.26+.2*(1+Math.sin(time*.001+p.phase))/2;ctx.fillStyle=p.gold?"rgba(255,199,119,"+alpha+")":"rgba(133,245,184,"+alpha+")";ctx.beginPath();ctx.arc(p.x,p.y,p.size,0,Math.PI*2);ctx.fill();}raf=requestAnimationFrame(draw);}
const targets=[...document.querySelectorAll(".section-head,.features article,.steps article,.install-card,.preview,.faq details,.cta")];
let revealObserver;
if("IntersectionObserver" in window){
revealObserver=new IntersectionObserver(entries=>{for(const entry of entries){if(entry.isIntersecting){entry.target.classList.add("is-visible");revealObserver.unobserve(entry.target);}}},{threshold:.08,rootMargin:"0px 0px -24px 0px"});
for(const [i,el] of targets.entries()){el.dataset.reveal="";el.style.setProperty("--reveal-delay",el.matches(".features article")?String((i%3)*65)+"ms":"0ms");if(el.getBoundingClientRect().top<innerHeight-35)el.classList.add("is-visible");else revealObserver.observe(el);}
root.classList.add("motion-ready");
if(hero)new IntersectionObserver(([entry])=>{heroVisible=entry.isIntersecting;if(heroVisible)startField();else stopField();},{threshold:.01}).observe(hero);
}
function applyMotion(){const off=motionIsOff();root.classList.toggle("motion-off",off);motionToggle.setAttribute("aria-pressed",String(!off));motionLabel.textContent=reduced.matches?"Анимации отключены системой":off?"Включить анимации":"Выключить анимации";motionToggle.disabled=reduced.matches; if(off){stopField();if(ctx)ctx.clearRect(0,0,w,h);for(const el of targets){el.classList.add("is-visible");revealObserver?.unobserve(el);}}else{sizeField();startField();}}
motionToggle.addEventListener("click",()=>{manualOff=!manualOff;try{localStorage.setItem("pumba-motion",manualOff?"off":"on");}catch{}applyMotion();});
reduced.addEventListener?.("change",applyMotion);
document.addEventListener("visibilitychange",()=>{if(document.hidden)stopField();else startField();});
let resizePending=false;
window.addEventListener("resize",()=>{if(resizePending)return;resizePending=true;requestAnimationFrame(()=>{resizePending=false;if(!motionIsOff()){sizeField();startField();}updateProgress();});},{passive:true});
let scrollPending=false;
const meter=document.querySelector(".scroll-meter");
function updateProgress(){const range=Math.max(1,document.documentElement.scrollHeight-innerHeight);meter.style.transform="scaleX("+Math.max(0,Math.min(1,scrollY/range))+")";scrollPending=false;}
window.addEventListener("scroll",()=>{if(!scrollPending){scrollPending=true;requestAnimationFrame(updateProgress);}},{passive:true});
if(matchMedia("(hover: hover) and (pointer: fine)").matches){
heroVisual.addEventListener("pointermove",e=>{if(motionIsOff())return;const r=heroVisual.getBoundingClientRect();heroVisual.style.setProperty("--tilt-x",((.5-(e.clientY-r.top)/r.height)*9).toFixed(2)+"deg");heroVisual.style.setProperty("--tilt-y",(((e.clientX-r.left)/r.width-.5)*11).toFixed(2)+"deg");},{passive:true});
heroVisual.addEventListener("pointerleave",()=>{heroVisual.style.setProperty("--tilt-x","0deg");heroVisual.style.setProperty("--tilt-y","0deg");});
document.querySelectorAll(".features article").forEach(card=>card.addEventListener("pointermove",e=>{if(motionIsOff())return;const r=card.getBoundingClientRect();card.style.setProperty("--glow-x",(e.clientX-r.left)+"px");card.style.setProperty("--glow-y",(e.clientY-r.top)+"px");},{passive:true}));
}
updateProgress();applyMotion();
