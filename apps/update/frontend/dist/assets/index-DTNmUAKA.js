(function(){const r=document.createElement("link").relList;if(r&&r.supports&&r.supports("modulepreload"))return;for(const e of document.querySelectorAll('link[rel="modulepreload"]'))i(e);new MutationObserver(e=>{for(const t of e)if(t.type==="childList")for(const n of t.addedNodes)n.tagName==="LINK"&&n.rel==="modulepreload"&&i(n)}).observe(document,{childList:!0,subtree:!0});function c(e){const t={};return e.integrity&&(t.integrity=e.integrity),e.referrerPolicy&&(t.referrerPolicy=e.referrerPolicy),e.crossOrigin==="use-credentials"?t.credentials="include":e.crossOrigin==="anonymous"?t.credentials="omit":t.credentials="same-origin",t}function i(e){if(e.ep)return;e.ep=!0;const t=c(e);fetch(e.href,t)}})();const s="/assets/logo-BOifepPV.png";document.querySelector("#app").innerHTML=`
  <img alt="MultiWorker" src="${s}">
  <div class="mill"></div>
  <div class="bar"><span id="fill"></span></div>
  <strong id="percent">0%</strong>
  <p id="note"></p>
`;async function l(){const o=await window.go.main.App.Percent(),r=await window.go.main.App.Note();document.querySelector("#fill").style.width=o+"%",document.querySelector("#percent").textContent=o+"%",document.querySelector("#note").textContent=r||""}setInterval(()=>{l().catch(()=>{})},100);
