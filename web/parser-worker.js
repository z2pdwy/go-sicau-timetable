'use strict';

importScripts('./wasm_exec.js');

self.onmessage = async ({ data: { wasm, bytes } }) => {
  try {
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
    self.timetableBytes = bytes;
    await go.run(instance);
    self.postMessage(JSON.parse(self.timetableResult));
  } catch {
    self.postMessage(null);
  }
};
