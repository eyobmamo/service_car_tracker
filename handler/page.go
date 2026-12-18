package handler

// import (
// 	"fmt"
// 	"net/http"
// )

// func (h *Handler) DriverPage(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/html; charset=utf-8")
// 	fmt.Fprint(w, driverPage)
// }

// const driverPage = `<!doctype html>
// <meta name="viewport" content="width=device-width,initial-scale=1">
// <title>Shuttle Driver</title>
// <body style="font-family:sans-serif;text-align:center;padding:30px">
// <h2>🚌 Shuttle Driver</h2>
// <input id="t" placeholder="Vehicle token" type="password" style="font-size:18px;padding:10px;width:80%"><br><br>
// <button id="b" style="font-size:22px;padding:14px 30px">Start trip</button>
// <p id="s">Not sharing</p>
// <script>
// let watch = null, lock = null, last = 0;
// b.onclick = async () => {
//   if (watch !== null) {
//     navigator.geolocation.clearWatch(watch); watch = null;
//     if (lock) lock.release();
//     b.textContent = "Start trip"; s.textContent = "Not sharing"; return;
//   }
//   try { lock = await navigator.wakeLock.request("screen"); } catch (e) {}
//   watch = navigator.geolocation.watchPosition(async p => {
//     if (Date.now() - last < 5000) return;
//     last = Date.now();
//     try {
//       const r = await fetch("/api/location", {method: "POST",
//         headers: {"Content-Type": "application/json"},
//         body: JSON.stringify({token: t.value, lat: p.coords.latitude, lon: p.coords.longitude})});
//       s.textContent = r.ok ? "Sharing... last sent " + new Date().toLocaleTimeString()
//         : (r.status === 401 ? "Wrong token" : "Server error " + r.status);
//     } catch (e) { s.textContent = "Network error, retrying..."; }
//   }, e => s.textContent = "GPS error: " + e.message,
//   {enableHighAccuracy: true, maximumAge: 5000});
//   b.textContent = "End trip";
// };
// </script>
// `
