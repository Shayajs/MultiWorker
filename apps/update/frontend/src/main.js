import './style.css';
import logo from './logo.png';

document.querySelector('#app').innerHTML = `
  <img alt="MultiWorker" src="${logo}">
  <div class="mill"></div>
  <div class="bar"><span id="fill"></span></div>
  <strong id="percent">0%</strong>
  <p id="note"></p>
`;

async function tick() {
  const percent = await window.go.main.App.Percent();
  const note = await window.go.main.App.Note();
  document.querySelector('#fill').style.width = percent + '%';
  document.querySelector('#percent').textContent = percent + '%';
  document.querySelector('#note').textContent = note || '';
}

setInterval(() => {
  tick().catch(() => {});
}, 100);
