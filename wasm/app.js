const go = new Go();

async function boot() {
  const response = await fetch("./app.wasm");
  if (!response.ok) {
    throw new Error(`unable to fetch app.wasm: ${response.status}`);
  }

  const bytes = await response.arrayBuffer();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  await go.run(instance);
}

boot().catch((err) => {
  console.error(err);
  const status = document.getElementById("status");
  if (status) {
    status.textContent = err.message;
    status.className = "status error";
  }
});
