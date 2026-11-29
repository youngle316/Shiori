import { defineConfig } from "mygo-cli";
import pkg from "./package.json" with { type: "json" };

// The two values of the release. Until they are set, builds are signed ad
// hoc and have no updates; the release workflow refuses to run.
//
// UPDATE_PUBLIC_KEY: the contents of mygo-update.pub (`go tool mygo keygen`).
// The private key stays out of the repository, in the MYGO_UPDATER_PRIVATE_KEY
// secret: apps accept only updates signed with it.
const UPDATE_PUBLIC_KEY = "q/3L8eaorAa/Sa1ZamCChbfaOdwujYjdrAUiRKlisIc=";
// SIGNING_IDENTITY: the Apple Development certificate of the Personal Team,
// as `security find-identity -v -p codesigning` prints it. Every version
// must be signed with it, or macOS asks again for the Keychain item.
const SIGNING_IDENTITY = "Apple Development: youngle316@gmail.com (K542289BP9)";

export default defineConfig({
  name: "Shiori",
  slug: "shiori",
  identifier: "com.youngle316.shiori",
  // The version is package.json's; the release workflow checks the tag.
  version: pkg.version,
  out: "build",
  // The whiteboard window's page (web/).
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "web/dist",
  bindings: "web/src/mygo.ts",
  // The source of resources/icon.png, which the app does not need.
  resourcesExclude: ["icon.svg"],
  ...(UPDATE_PUBLIC_KEY && {
    updates: { publicKey: UPDATE_PUBLIC_KEY, github: "youngle316/Shiori" },
  }),
  macos: {
    minimumSystemVersion: "13.0",
    // A menu bar app: no Dock icon, no app menu.
    infoPlist: { LSUIElement: true },
    // SHIORI_SIGNING_IDENTITY overrides it, such as "-" to build ad hoc.
    signingIdentity: process.env.SHIORI_SIGNING_IDENTITY || SIGNING_IDENTITY || "-",
  },
});
