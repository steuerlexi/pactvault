// App-Version — wird zur Build-Zeit aus der VERSION-Datei im Repo-Root
// injiziert (siehe vite.config.js, `define: __APP_VERSION__`).
// Fallback außerhalb des Vite-Builds (z.B. Node-Skripte): 'dev'.
export const APP_VERSION =
	typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : 'dev'

export default APP_VERSION