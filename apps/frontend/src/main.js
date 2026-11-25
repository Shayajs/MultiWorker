import './style.css';
import logo from './assets/images/logo.png';
import {Close, GetSettings, Open, SaveSettings, Start, Status, Stop, Sync, Update} from '../wailsjs/go/main/App';

document.querySelector('#app').innerHTML = `
  <header>
    <img id="logo" alt="MultiWorker" src="${logo}">
    <div>
      <h1>MultiWorker <span id="version"></span></h1>
      <p id="note"></p>
    </div>
  </header>
  <section class="grid">
    <div class="players"><span>En jeu</span><strong id="players">...</strong></div>
    <div><span>Nom</span><strong id="name">...</strong></div>
    <div><span>Jeu</span><strong id="address">...</strong></div>
    <div><span>Serveur</span><strong id="server">...</strong></div>
    <div><span>Carte</span><strong id="sync">...</strong></div>
    <div class="plugin-cell"><span>Plugin</span><button id="plugins" type="button">Voir</button></div>
  </section>
  <section class="actions">
    <button id="start">Demarrer</button>
    <button id="stop">Eteindre</button>
    <button id="open">Ouvrir</button>
    <button id="close">Fermer</button>
    <button id="syncbtn">Recuperer</button>
    <button id="updatebtn">Mettre a jour</button>
    <button id="settingsbtn">Parametres</button>
  </section>
  <pre id="log"></pre>
  <div id="modal" class="modal hidden">
    <div class="sheet">
      <header>
        <h2>Plugin</h2>
        <button id="modal-close" type="button">Fermer</button>
      </header>
      <ul id="plugin-list"></ul>
    </div>
  </div>
  <div id="settings-modal" class="modal hidden">
    <div class="sheet">
      <header>
        <h2>Parametres</h2>
        <button id="settings-close" type="button">Fermer</button>
      </header>
      <h3>Ce PC</h3>
      <div class="local-settings">
        <label>RAM
          <select id="ram">
            <option>1G</option>
            <option>2G</option>
            <option>4G</option>
            <option>8G</option>
          </select>
        </label>
        <label>Rendu
          <select id="view">
            <option>6</option>
            <option>8</option>
            <option>10</option>
            <option>12</option>
            <option>16</option>
            <option>32</option>
          </select>
        </label>
        <label>Simulation
          <select id="sim">
            <option>4</option>
            <option>6</option>
            <option>8</option>
            <option>10</option>
            <option>12</option>
          </select>
        </label>
        <label>ViaVersion <input id="via" type="checkbox"></label>
        <label>ViaBackwards <input id="back" type="checkbox"></label>
        <label>Relais <input id="relay" type="checkbox"></label>
        <p>Pris en compte au prochain Demarrer.</p>
      </div>
      <h3>Serveur</h3>
      <ul class="server-facts">
        <li><span>Monde</span> 1.20.1</li>
        <li><span>Seed</span> <strong id="seed">...</strong></li>
        <li><span>Mode</span> en ligne</li>
        <li><span>Vol</span> autorise</li>
        <li><span>Master</span> 51.38.36.52:35353</li>
      </ul>
    </div>
  </div>
`;

function escapeText(value) {
  return String(value).replace(/[&<>"']/g, (char) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  }[char]));
}

function renderPlugins(plugins) {
  const list = document.querySelector('#plugin-list');
  if (!plugins || plugins.length === 0) {
    list.innerHTML = "<li><span>Aucun plugin</span></li>";
    return;
  }
  list.innerHTML = plugins.map((plugin) => `
    <li>
      <strong>${escapeText(plugin.name)}</strong>
      <span>${escapeText(plugin.reason || "")}</span>
    </li>
  `).join("");
}

function readForm() {
  const view = Number(document.querySelector('#view').value);
  let simulation = Number(document.querySelector('#sim').value);
  if (simulation > view) {
    simulation = view;
    document.querySelector('#sim').value = String(view);
  }
  return {
    ram: document.querySelector('#ram').value,
    viaVersion: document.querySelector('#via').checked,
    viaBackwards: document.querySelector('#back').checked,
    relay: document.querySelector('#relay').checked,
    viewDistance: view,
    simulationDistance: simulation,
  };
}

async function refresh() {
  const status = await Status();
  document.querySelector('#name').textContent = status.name;
  document.querySelector('#version').textContent = status.version;
  document.querySelector('#address').textContent = status.address;
  document.querySelector('#server').textContent = status.server;
  document.querySelector('#sync').textContent = status.sync;
  document.querySelector('#players').textContent = status.players || "...";
  document.querySelector('#seed').textContent = status.seed || "...";
  renderPlugins(status.plugins);
  const required = status.required || "";
  document.querySelector('#via').disabled = required.includes("ViaVersion");
  document.querySelector('#back').disabled = required.includes("ViaBackwards");
  document.querySelector('#note').textContent = status.note;
  document.querySelector('#updatebtn').textContent = status.update || "Mettre a jour";
  const log = document.querySelector('#log');
  if (log.textContent !== status.log) {
    log.textContent = status.log;
    log.scrollTop = log.scrollHeight;
  }
}

GetSettings().then((settings) => {
  document.querySelector('#ram').value = settings.ram;
  document.querySelector('#view').value = String(settings.viewDistance || 10);
  document.querySelector('#sim').value = String(settings.simulationDistance || 6);
  document.querySelector('#via').checked = settings.viaVersion;
  document.querySelector('#back').checked = settings.viaBackwards;
  document.querySelector('#relay').checked = settings.relay;
});

document.querySelector('#start').onclick = () => Start();
document.querySelector('#stop').onclick = () => Stop();
document.querySelector('#open').onclick = () => Open();
document.querySelector('#close').onclick = () => Close();
document.querySelector('#syncbtn').onclick = () => Sync();
document.querySelector('#updatebtn').onclick = () => Update();
document.querySelector('#plugins').onclick = () => {
  document.querySelector('#modal').classList.remove('hidden');
};
document.querySelector('#modal-close').onclick = () => {
  document.querySelector('#modal').classList.add('hidden');
};
document.querySelector('#modal').onclick = (event) => {
  if (event.target.id === 'modal') {
    event.currentTarget.classList.add('hidden');
  }
};
document.querySelector('#settingsbtn').onclick = () => {
  document.querySelector('#settings-modal').classList.remove('hidden');
};
document.querySelector('#settings-close').onclick = () => {
  document.querySelector('#settings-modal').classList.add('hidden');
};
document.querySelector('#settings-modal').onclick = (event) => {
  if (event.target.id === 'settings-modal') {
    event.currentTarget.classList.add('hidden');
  }
};
for (const id of ['ram', 'view', 'sim', 'via', 'back', 'relay']) {
  document.querySelector('#' + id).onchange = () => SaveSettings(readForm());
}

refresh();
setInterval(refresh, 1000);
