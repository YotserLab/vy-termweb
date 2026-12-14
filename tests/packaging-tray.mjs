// Structural packaging tests for the tray feature — run: node tests/packaging-tray.mjs
import assert from "node:assert";
import { readFileSync } from "node:fs";

const root = new URL("..", import.meta.url).pathname;
const read = (p) => readFileSync(root + p, "utf8");

// DIST-R09: flatpak finish-args must include the session bus for the StatusNotifierItem.
function test_DIST_R09_flatpak_session_bus() {
  const yml = read("packaging/flatpak/io.github.yotserlab.vytermweb.yml");
  const finish = yml.split("finish-args:")[1]?.split("\n  \n")[0] ?? yml;
  assert.match(finish, /--socket=session-bus/, "finish-args missing --socket=session-bus");
}

// DIST-R01: linux/windows targets keep static CGO_ENABLED=0 builds.
function test_DIST_R01_linux_windows_static() {
  const sh = read("scripts/build-go.sh");
  assert.match(sh, /CGO_ENABLED=0 GOOS="\$GOOS"/, "linux/windows build lost CGO_ENABLED=0");
}

// DIST-R01: darwin requires CGO and a macOS host; cross-compilation is skipped with a warning.
function test_DIST_R01_darwin_needs_macos_runner() {
  const sh = read("scripts/build-go.sh");
  assert.match(sh, /CGO_ENABLED=1 GOOS="\$GOOS"/, "darwin build must enable CGO");
  assert.match(sh, /skipping \$GOOS\/\$GOARCH — darwin builds require a macOS runner/, "missing cross-skip guard");
}

// DIST-R01: the release workflow has a macos job building the darwin targets.
function test_DIST_R01_release_macos_job() {
  const yml = read(".github/workflows/release.yml");
  assert.match(yml, /runs-on: macos-latest/, "no macos runner job");
  assert.match(yml, /build-go\.sh darwin/, "macos job does not build darwin targets");
}

// TRA-R09: the Linux tray must be pure Go — no cgo anywhere in its files.
function test_TRA_R09_linux_tray_no_cgo() {
  for (const f of ["backend/tray_linux.go", "backend/tray_dbus.go"]) {
    assert.doesNotMatch(read(f), /import\s+"C"|\/\/\s*#cgo/, f + " uses cgo");
  }
}

for (const [name, fn] of Object.entries({
  test_TRA_R09_linux_tray_no_cgo,
  test_DIST_R09_flatpak_session_bus,
  test_DIST_R01_linux_windows_static,
  test_DIST_R01_darwin_needs_macos_runner,
  test_DIST_R01_release_macos_job,
})) {
  fn();
  console.log("ok -", name);
}
console.log("packaging-tray: all tests passed");
