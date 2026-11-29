import './style.css';
import logo from './assets/images/logo.png';
import {Close, GetSettings, Open, SaveSettings, Start, Status, Stop, Sync, Update} from '../wailsjs/go/main/App';

document.querySelector('#app').innerHTML = `
  <div id="splash" aria-hidden="true">
    <img alt="" src="${logo}">
    <strong>MultiWorker</strong>
  </div>
  <header>
    <img id="logo" alt="MultiWorker" src="${logo}">
    <div>
      <h1>MultiWorker <span id="version"></span></h1>
      <p id="note"></p>
    </div>
    <div class="tools">
      <button id="changesbtn" class="icon" type="button" aria-label="Versions">
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <rect x="2" y="1" width="11" height="14" fill="#3f2a14"/>
          <rect x="3" y="2" width="9" height="12" fill="#e8dcc0"/>
          <rect x="3" y="2" width="3" height="12" fill="#8b5a2b"/>
          <rect x="4" y="3" width="1" height="10" fill="#c49a6c"/>
          <rect x="8" y="4" width="3" height="1" fill="#5a4632"/>
          <rect x="8" y="7" width="3" height="1" fill="#5a4632"/>
          <rect x="8" y="10" width="2" height="1" fill="#5a4632"/>
          <rect x="11" y="2" width="2" height="4" fill="#aa3333"/>
        </svg>
      </button>
      <button id="settingsbtn" class="icon" type="button" aria-label="Parametres">
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <rect x="6" y="0" width="4" height="3" fill="#c6c6c6"/>
          <rect x="6" y="2" width="4" height="1" fill="#8b8b8b"/>
          <rect x="6" y="13" width="4" height="3" fill="#5a5a5a"/>
          <rect x="0" y="6" width="3" height="4" fill="#c6c6c6"/>
          <rect x="2" y="6" width="1" height="4" fill="#8b8b8b"/>
          <rect x="13" y="6" width="3" height="4" fill="#5a5a5a"/>
          <rect x="2" y="2" width="3" height="3" fill="#c6c6c6"/>
          <rect x="11" y="2" width="3" height="3" fill="#8b8b8b"/>
          <rect x="2" y="11" width="3" height="3" fill="#5a5a5a"/>
          <rect x="11" y="11" width="3" height="3" fill="#3a3a3a"/>
          <rect x="4" y="4" width="8" height="8" fill="#8b8b8b"/>
          <rect x="4" y="4" width="8" height="1" fill="#d0d0d0"/>
          <rect x="4" y="4" width="1" height="8" fill="#d0d0d0"/>
          <rect x="4" y="11" width="8" height="1" fill="#3a3a3a"/>
          <rect x="11" y="4" width="1" height="8" fill="#3a3a3a"/>
          <rect x="6" y="6" width="4" height="4" fill="#1a1a1a"/>
          <rect x="7" y="7" width="1" height="1" fill="#5a5a5a"/>
        </svg>
      </button>
      <button id="updatebtn" class="icon update-mark" type="button" aria-label="Mettre a jour">
        <svg viewBox="0 0 16 16" aria-hidden="true">
          <rect x="7" y="1" width="2" height="5" fill="currentColor"/>
          <rect x="4" y="5" width="8" height="2" fill="currentColor"/>
          <rect x="5" y="7" width="6" height="2" fill="currentColor"/>
          <rect x="6" y="9" width="4" height="1" fill="currentColor"/>
          <rect x="2" y="12" width="12" height="1" fill="#d0d0d0"/>
          <rect x="2" y="13" width="12" height="1" fill="#8b8b8b"/>
          <rect x="2" y="14" width="12" height="1" fill="#3a3a3a"/>
          <rect x="2" y="12" width="1" height="3" fill="#d0d0d0"/>
          <rect x="13" y="12" width="1" height="3" fill="#3a3a3a"/>
        </svg>
      </button>
    </div>
  </header>
  <section class="play">
    <ol class="steps">
      <li>Demarre ici</li>
      <li>Ouvre Minecraft</li>
      <li>Multijoueur, puis Direct</li>
    </ol>
    <div id="servers" class="servers"></div>
    <div class="play-actions">
      <button id="start" class="play-go" type="button">Demarrer</button>
      <button id="stop" class="play-stop" type="button">Eteindre</button>
    </div>
    <p id="state-line"></p>
  </section>
  <section class="grid">
    <div class="players"><span>En jeu</span><strong id="players">...</strong></div>
    <div><span>Ton PC</span><strong id="name">...</strong></div>
    <div><span>Etat</span><strong id="server">...</strong></div>
    <div><span>Carte</span><strong id="sync">...</strong></div>
    <div class="plugin-cell"><span>Plugins</span><button id="plugins" type="button">Voir</button></div>
  </section>
  <section class="actions">
    <button id="open" type="button">Dossier</button>
    <button id="syncbtn" type="button">Recuperer</button>
    <button id="close" type="button">Fermer</button>
  </section>
  <section class="journal">
    <span>Journal</span>
    <pre id="log"></pre>
  </section>
  <div id="modal" class="modal hidden">
    <div class="sheet">
      <header>
        <h2>Plugin</h2>
        <button id="modal-close" type="button">Fermer</button>
      </header>
      <ul id="plugin-list"></ul>
    </div>
  </div>
  <div id="ip-modal" class="modal hidden">
    <div class="sheet">
      <header>
        <h2>Autre IP</h2>
        <button id="ip-close" type="button">Fermer</button>
      </header>
      <div id="other-ips" class="servers"></div>
    </div>
  </div>
  <div id="changes-modal" class="modal hidden">
    <div class="sheet">
      <header>
        <h2>Versions</h2>
        <button id="changes-close" type="button">Fermer</button>
      </header>
      <ul id="changes"></ul>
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

const splash = document.querySelector('#splash');
if (splash) {
  const dropSplash = (event) => {
    if (event && event.animationName !== 'splash-out') {
      return;
    }
    splash.remove();
  };
  splash.addEventListener('animationend', dropSplash);
  setTimeout(dropSplash, 1400);
}

let addressBook = [];

function addressRow(item, index) {
  return `
    <div class="address-row">
      <div>
        <span>${escapeText(item.name)}</span>
        <strong>${escapeText(item.address)}</strong>
      </div>
      <button type="button" data-copy="${index}">Copier</button>
    </div>
  `;
}

function renderServers(servers, fallback) {
  const box = document.querySelector('#servers');
  const list = servers && servers.length ? servers : [{name: "Java", address: fallback || "..."}];
  addressBook = list;
  const html = `
    <div class="address-row">
      <div>
        <span>${escapeText(list[0].name || "Java")}</span>
        <strong>${escapeText(list[0].address)}</strong>
      </div>
      <div class="address-actions">
        <button type="button" data-copy="0">Copier</button>
        <button id="others" type="button">Autre IP</button>
      </div>
    </div>
  `;
  if (box.dataset.sig === html) {
    return;
  }
  box.dataset.sig = html;
  box.innerHTML = html;
}

function escapeText(value) {
  return String(value).replace(/[&<>"']/g, (char) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  }[char]));
}

function renderPlayers(text) {
  const box = document.querySelector('#players');
  const names = String(text || "").split(",").map((name) => name.trim()).filter((name) => name && name !== "Personne" && name !== "...");
  if (names.length === 0) {
    box.innerHTML = "<em>Personne</em>";
    return;
  }
  box.innerHTML = names.map((name) => `<b>${escapeText(name)}</b>`).join("");
}

function renderChanges(changes) {
  const box = document.querySelector('#changes');
  const list = changes && changes.length ? changes : [];
  const html = list.map((item) => `
    <li>
      <strong>${escapeText(item.version)}</strong>
      <span>${escapeText(item.text)}</span>
    </li>
  `).join("") || `<li><span>Aucune note.</span></li>`;
  if (box.dataset.sig === html) {
    return;
  }
  box.dataset.sig = html;
  box.innerHTML = html;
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
  renderServers(status.servers, status.address);
  const server = document.querySelector('#server');
  server.textContent = status.server;
  const running = status.server === "en cours" || status.server === "bibliotheques";
  server.className = status.server === "bibliotheques" ? "wait" : running ? "on" : "off";
  document.querySelector('#start').disabled = running;
  document.querySelector('#stop').disabled = !running;
  const state = document.querySelector('#state-line');
  if (status.server === "bibliotheques") {
    state.textContent = "Telechargement en cours. Laisse la fenetre ouverte.";
  } else if (running) {
    state.textContent = "C est pret. Colle une adresse dans Minecraft.";
  } else {
    state.textContent = "Le serveur de ce PC est eteint.";
  }
  document.querySelector('#sync').textContent = status.sync;
  renderPlayers(status.players);
  document.querySelector('#seed').textContent = status.seed || "...";
  renderPlugins(status.plugins);
  const required = status.required || "";
  document.querySelector('#via').disabled = required.includes("ViaVersion");
  document.querySelector('#back').disabled = required.includes("ViaBackwards");
  document.querySelector('#note').textContent = status.note;
  renderChanges(status.changes);
  const update = document.querySelector('#updatebtn');
  update.classList.toggle('ready', status.update === "Installer");
  update.disabled = status.update !== "Installer";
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

document.querySelector('#servers').onclick = async (event) => {
  if (event.target.id === 'others') {
    const box = document.querySelector('#other-ips');
    const rest = addressBook.slice(1);
    box.innerHTML = rest.map((item, index) => addressRow(item, index + 1)).join("") || `<p>Aucune autre adresse.</p>`;
    document.querySelector('#ip-modal').classList.remove('hidden');
    return;
  }
  const button = event.target.closest('button[data-copy]');
  if (!button) {
    return;
  }
  const address = button.closest('.address-row').querySelector('strong').textContent;
  try {
    await navigator.clipboard.writeText(address);
    button.textContent = "Copie";
  } catch {
    button.textContent = address;
  }
  setTimeout(() => {
    button.textContent = "Copier";
  }, 1500);
};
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
document.querySelector('#other-ips').onclick = async (event) => {
  const button = event.target.closest('button[data-copy]');
  if (!button) {
    return;
  }
  const address = button.closest('.address-row').querySelector('strong').textContent;
  try {
    await navigator.clipboard.writeText(address);
    button.textContent = "Copie";
  } catch {
    button.textContent = address;
  }
  setTimeout(() => {
    button.textContent = "Copier";
  }, 1500);
};
document.querySelector('#ip-close').onclick = () => {
  document.querySelector('#ip-modal').classList.add('hidden');
};
document.querySelector('#ip-modal').onclick = (event) => {
  if (event.target.id === 'ip-modal') {
    event.currentTarget.classList.add('hidden');
  }
};
document.querySelector('#changesbtn').onclick = () => {
  document.querySelector('#changes-modal').classList.remove('hidden');
};
document.querySelector('#changes-close').onclick = () => {
  document.querySelector('#changes-modal').classList.add('hidden');
};
document.querySelector('#changes-modal').onclick = (event) => {
  if (event.target.id === 'changes-modal') {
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
