// The same file works in Chrome (chrome.*) and Firefox (browser.*)
const api = globalThis.browser ?? globalThis.chrome;
const FIELDS = { bpath: "", bstrategy: "none", tohrecent: "5", tohlevel: "8", psint: "10", tint: "4", fint: "5" };

function saveOptions(e) {
  e.preventDefault();
  const values = {};
  for (const key in FIELDS) values[key] = document.querySelector("#" + key).value;
  api.storage.sync.set(values).then(() => {
    const icons = api.runtime.getManifest().icons || {};
    api.notifications.create({
      "type": "basic",
      "title": "Timimi-D preferences SAVED",
      "iconUrl": api.runtime.getURL(Object.values(icons)[0] || ""),
      "message": "They apply from the next save on"
    });
  });
}

function restoreOptions() {
  api.storage.sync.get(Object.keys(FIELDS)).then(result => {
    for (const key in FIELDS) document.querySelector("#" + key).value = result[key] || FIELDS[key];
    output.innerHTML = slider.value;
  }, error => console.log(`Error: ${error}`));
}

document.addEventListener("DOMContentLoaded", restoreOptions);
document.querySelector("form").addEventListener("submit", saveOptions);

var slider = document.getElementById("tohlevel");
var output = document.getElementById("rangeout");
output.innerHTML = slider.value;

slider.oninput = function() {
  output.innerHTML = this.value;
};



// Ensuring that only integers are entered to tohrecent and psint

function setInputFilter(textbox, inputFilter) {
  [
    "input",
    "keydown",
    "keyup",
    "mousedown",
    "mouseup",
    "select",
    "contextmenu",
    "drop"
  ].forEach(function(event) {
    textbox.addEventListener(event, function() {
      if (inputFilter(this.value)) {
        this.oldValue = this.value;
        this.oldSelectionStart = this.selectionStart;
        this.oldSelectionEnd = this.selectionEnd;
      } else if (this.hasOwnProperty("oldValue")) {
        this.value = this.oldValue;
        this.setSelectionRange(this.oldSelectionStart, this.oldSelectionEnd);
      }
    });
  });
}

setInputFilter(document.getElementById("tohrecent"), function(value) {
  return /^-?\d*$/.test(value);
});

setInputFilter(document.getElementById("psint"), function(value) {
  return /^-?\d*$/.test(value);
});

setInputFilter(document.getElementById("tint"), function(value) {
  return /^-?\d*$/.test(value);
});

setInputFilter(document.getElementById("fint"), function(value) {
  return /^-?\d*$/.test(value);
});