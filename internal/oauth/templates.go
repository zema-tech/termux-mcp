package oauth

// Consent and landing page HTML (inlined — no go:embed, works on all Go versions).
//
// Design: a Termux-flavoured authorization terminal, not a generic SaaS
// card. Black on white, official MCP icon as hero (inlined data-URI — no CDN),
// monospace micro-labels, square corners with tick marks, a window chrome bar,
// numbered permission rows with ON/OFF state pills, and CSS-only motion
// (staggered entrance, travelling pulse on the client→device connector,
// blinking cursor). Client name/logo and redirect host are injected at render
// time from the OAuth request — never hard-coded to a single vendor.
// No JavaScript, no webfonts. External assets only for the *client* logo URI
// (declared by the OAuth client). Animation respects prefers-reduced-motion.

const consentHTML = `<!DOCTYPE html>
<html lang="it"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="color-scheme" content="light">
<title>Autorizza · termux-mcp</title>
<style>
":root{
  --bg:#f5f5f3;--panel:#ffffff;--panel-2:#ffffff;--line:#111111;--line-soft:#e2e2de;
  --text:#0a0a0a;--muted:#4d4d4d;--faint:#8a8a86;
  --phos:#0a0a0a;--phos-dim:#eeeeea;
  --amber:#0a0a0a;--amber-dim:#f2f2ee;
  --red:#0a0a0a;
  --mono:ui-monospace,"SF Mono",SFMono-Regular,Menlo,Consolas,"Liberation Mono",monospace;
  --sans:ui-sans-serif,system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;
}
*{box-sizing:border-box}
html,body{height:100%}
body{
  margin:0;font-family:var(--sans);color:var(--text);
  background:
    radial-gradient(900px 480px at 85% -10%, rgba(0,0,0,.06), transparent 60%),
    var(--bg);
  display:flex;align-items:center;justify-content:center;
  padding:max(1.25rem, env(safe-area-inset-top)) 1.1rem max(1.25rem, env(safe-area-inset-bottom));
  min-height:100%;position:relative;overflow-x:hidden;
}
/* faint blueprint grid, drifting very slowly */
body::before{
  content:"";position:fixed;inset:-60px;pointer-events:none;
  background:
    linear-gradient(var(--line-soft) 1px, transparent 1px),
    linear-gradient(90deg, var(--line-soft) 1px, transparent 1px);
  background-size:44px 44px;opacity:.5;
  mask-image:radial-gradient(ellipse 90% 80% at 50% 40%, #000 30%, transparent 75%);
  -webkit-mask-image:radial-gradient(ellipse 90% 80% at 50% 40%, #000 30%, transparent 75%);
  animation:grid-drift 40s linear infinite;
}
@keyframes grid-drift{to{transform:translate(44px,44px)}}
.shell{width:100%;max-width:27rem;position:relative}
.brand{
  display:flex;align-items:baseline;gap:.55rem;justify-content:space-between;
  margin-bottom:.9rem;font-family:var(--mono);font-size:.78rem;color:var(--muted);
  animation:rise .5s ease both;
}
.brand .mark{color:var(--phos);font-weight:700;letter-spacing:.02em}
.brand .mark::before{content:"⌁ ";color:var(--amber)}
.brand .ver{color:var(--faint)}
.hero-logo{display:flex;flex-direction:column;align-items:center;gap:.45rem;margin-bottom:1rem;animation:rise .5s ease both}
.hero-logo .logo-badge{width:88px;height:88px;border-radius:18px;overflow:hidden;border:1.5px solid #111;background:#0a0a0a;box-shadow:6px 6px 0 #111;animation:float 5s ease-in-out infinite}
.hero-logo .logo-badge img{width:100%;height:100%;object-fit:cover;display:block}
@keyframes float{0%,100%{transform:translateY(0)}50%{transform:translateY(-5px)}}
.hero-logo .wordmark{font-family:var(--mono);font-weight:800;font-size:1.05rem;letter-spacing:.06em;color:#0a0a0a}
.hero-logo .wordmark::before{content:"⌁ "}
.hero-logo .tagline{font-family:var(--mono);font-size:.64rem;letter-spacing:.22em;text-transform:uppercase;color:var(--faint)}
@media (max-width:380px){
  .card{padding:0 1rem 1.1rem}
  .chrome{margin:0 -1rem 1rem;padding:.55rem 1rem}
  .actions{flex-direction:column-reverse}
}
.card{
  position:relative;background:linear-gradient(180deg,var(--panel-2),var(--panel) 34%);
  border:1px solid var(--line);border-radius:6px;
  box-shadow:10px 10px 0 #111111;
  padding:0 1.35rem 1.3rem;overflow:hidden;
  animation:rise .55s .05s ease both;
}
/* corner ticks */
.card::before,.card::after{content:"";position:absolute;width:14px;height:14px;pointer-events:none}
.card::before{top:-1px;left:-1px;border-top:2px solid var(--phos);border-left:2px solid var(--phos)}
.card::after{bottom:-1px;right:-1px;border-bottom:2px solid var(--phos);border-right:2px solid var(--phos)}
/* scanline sweep across the top edge */
.scan{position:absolute;top:0;left:0;right:0;height:1px;overflow:hidden}
.scan::after{
  content:"";position:absolute;top:0;left:-30%;width:30%;height:100%;
  background:linear-gradient(90deg,transparent,var(--phos),transparent);
  animation:sweep 3.2s ease-in-out infinite;
}
@keyframes sweep{0%{left:-30%}55%,100%{left:100%}}
.chrome{
  display:flex;align-items:center;gap:.45rem;margin:0 -1.35rem 1.15rem;
  padding:.6rem 1.35rem;border-bottom:1px solid var(--line-soft);
  font-family:var(--mono);font-size:.72rem;color:var(--faint);
  background:#fafaf8;
}
.chrome .dot{width:9px;height:9px;border-radius:50%;border:1px solid var(--line);background:#fff}
.chrome .dot:first-child{background:#111}
.chrome .dot:nth-child(2){background:#8a8a86}
.chrome .dot:nth-child(3){background:#d9d9d4}
.chrome .path{margin-left:.5rem;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.chrome .path b{color:var(--muted);font-weight:500}
@keyframes rise{from{opacity:0;transform:translateY(10px)}to{opacity:1;transform:none}}
.rise{animation:rise .5s ease both}
.d1{animation-delay:.10s}.d2{animation-delay:.16s}.d3{animation-delay:.22s}
.d4{animation-delay:.28s}.d5{animation-delay:.34s}.d6{animation-delay:.40s}
.badge{
  display:inline-flex;align-items:center;gap:.45rem;
  font-family:var(--mono);font-size:.68rem;font-weight:600;letter-spacing:.14em;text-transform:uppercase;
  color:var(--phos);border:1px solid #111;background:var(--phos-dim);
  padding:.3rem .6rem;border-radius:3px;margin-bottom:1rem;
}
.badge::before{content:"";width:6px;height:6px;border-radius:50%;background:var(--phos);animation:blink 1.6s steps(2,start) infinite}
@keyframes blink{50%{opacity:.25}}
.app-row{display:flex;align-items:center;gap:.9rem;margin-bottom:.4rem}
.app-logo,.app-avatar{
  width:3.4rem;height:3.4rem;border-radius:6px;object-fit:cover;flex:0 0 auto;
  background:#fff;border:1px solid var(--line);
}
.app-avatar{display:grid;place-items:center;font-family:var(--mono);font-size:1.3rem;font-weight:700;color:var(--phos)}
.logo-wrap{position:relative;flex:0 0 auto}
.logo-wrap::after{
  content:"";position:absolute;inset:-5px;border:1px dashed #111;border-radius:9px;
  animation:spin-slow 14s linear infinite;
}
@keyframes spin-slow{to{transform:rotate(360deg)}}
.app-meta{min-width:0}
.app-meta .name{font-weight:700;font-size:1.12rem;letter-spacing:-.01em;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.app-meta .sub{font-family:var(--mono);font-size:.72rem;color:var(--muted);margin-top:.2rem;letter-spacing:.03em}
/* client -> device connector with travelling pulse */
.link{display:flex;align-items:center;gap:.6rem;margin:.85rem 0 .2rem;font-family:var(--mono);font-size:.68rem;color:var(--faint);letter-spacing:.08em;text-transform:uppercase}
.link .wire{flex:1;height:1px;position:relative;background:repeating-linear-gradient(90deg,var(--line) 0 5px,transparent 5px 10px)}
.link .wire::after{
  content:"";position:absolute;top:-2px;left:0;width:5px;height:5px;border-radius:50%;
  background:#111;box-shadow:0 0 0 3px rgba(0,0,0,.12);
  animation:travel 2.4s ease-in-out infinite;
}
@keyframes travel{0%{left:0;opacity:0}15%{opacity:1}85%{opacity:1}100%{left:calc(100% - 5px);opacity:0}}
h1{font-size:1.32rem;line-height:1.25;margin:.7rem 0 .55rem;font-weight:750;letter-spacing:-.02em}
h1 .cursor{display:inline-block;width:.55em;height:1em;margin-left:.12em;vertical-align:-.12em;background:var(--phos);animation:blink 1.1s steps(2,start) infinite}
.lead{margin:0 0 1.1rem;color:var(--muted);line-height:1.55;font-size:.93rem}
.lead .client{color:var(--text);font-weight:650;border-bottom:2px solid #111}
.section-label{
  font-family:var(--mono);font-size:.68rem;letter-spacing:.16em;text-transform:uppercase;
  color:var(--faint);margin:0 0 .5rem;display:flex;align-items:center;gap:.6rem;
}
.section-label::after{content:"";flex:1;height:1px;background:var(--line-soft)}
.scopes{list-style:none;margin:0 0 1rem;padding:0;border:1px solid var(--line-soft);border-radius:6px;overflow:hidden}
.scopes li{
  display:flex;align-items:center;gap:.75rem;padding:.62rem .8rem;
  background:#fff;font-size:.87rem;line-height:1.4;
  transition:background .18s ease,transform .18s ease;
}
.scopes li+li{border-top:1px solid var(--line-soft)}
.scopes li:hover{background:#111;transform:translateX(2px)}
.scopes li:hover strong,.scopes li:hover .desc,.scopes li:hover .idx{color:#fff}
.scopes li:hover .pill.on{background:#fff;color:#111;border-color:#fff}
.scopes li:hover .pill.off{color:#ccc;border-color:#555}
.scopes .idx{font-family:var(--mono);font-size:.68rem;color:var(--faint);flex:0 0 auto}
.scopes .what{flex:1;min-width:0}
.scopes strong{display:block;font-weight:600;color:var(--text)}
.scopes .desc{color:var(--muted);font-size:.78rem;word-break:break-word}
.pill{
  flex:0 0 auto;font-family:var(--mono);font-size:.62rem;font-weight:700;letter-spacing:.12em;
  padding:.22rem .5rem;border-radius:3px;border:1px solid;
}
.pill.on{color:#fff;border-color:#111;background:#111}
.pill.off{color:var(--faint);border-color:var(--line);background:transparent}
.redirect-box{
  margin:0 0 1rem;padding:.7rem .8rem;border-radius:6px;font-size:.82rem;line-height:1.55;color:var(--muted);
  border:1.5px dashed #111;background:var(--amber-dim);
}
.redirect-box .tag{font-family:var(--mono);font-size:.64rem;font-weight:700;letter-spacing:.14em;color:var(--amber);text-transform:uppercase;display:block;margin-bottom:.25rem}
.redirect-box strong{color:var(--text);font-family:var(--mono);font-size:.86rem;word-break:break-all}
.note{margin:0 0 1.05rem;font-size:.78rem;color:var(--faint);line-height:1.5}
.token-box{
  margin:0 0 1.15rem;padding:.85rem .9rem;border-radius:6px;
  border:1px solid var(--line);background:#fafaf8;
}
.token-title{font-family:var(--mono);font-size:.74rem;font-weight:700;letter-spacing:.1em;text-transform:uppercase;margin-bottom:.4rem;display:flex;justify-content:space-between;align-items:baseline}
.token-title label{cursor:pointer}
.token-title #tok-req{color:var(--amber);font-size:.66rem;letter-spacing:.14em}
.token-help{margin:0 0 .65rem;font-size:.76rem;color:var(--muted);line-height:1.5}
.token-input{
  width:100%;padding:.72rem .75rem;border-radius:4px;border:1.5px solid #111;background:#fff;
  color:#0a0a0a;font-family:var(--mono);font-size:.86rem;caret-color:#0a0a0a;
  transition:border-color .18s ease,box-shadow .18s ease;
}
.token-input::placeholder{color:var(--faint)}
.token-input:focus{outline:none;border-color:#111;box-shadow:4px 4px 0 #111}
.token-input:disabled{opacity:.45}
.actions{display:flex;gap:.65rem}
button{
  flex:1;padding:.88rem 1rem;border-radius:5px;font-family:var(--mono);
  font-size:.86rem;font-weight:700;letter-spacing:.08em;text-transform:uppercase;
  cursor:pointer;position:relative;overflow:hidden;
  transition:transform .15s ease,filter .15s ease,background .15s ease,border-color .15s ease;
  -webkit-tap-highlight-color:transparent;
}
button:active{transform:translateY(1px) scale(.99)}
.approve{
  background:#0a0a0a;color:#fff;border:1.5px solid #0a0a0a;
  box-shadow:4px 4px 0 rgba(0,0,0,.25);
}
.approve::after{
  content:"";position:absolute;top:0;left:-70%;width:45%;height:100%;
  background:linear-gradient(105deg,transparent,rgba(255,255,255,.35),transparent);
  transform:skewX(-18deg);transition:left .5s ease;
}
.approve:hover{background:#262626}
.approve:hover::after{left:115%}
.deny{background:#fff;color:#0a0a0a;border:1.5px solid #0a0a0a}
.deny:hover{color:#fff;background:#0a0a0a}
button:focus-visible{outline:2px solid #0a0a0a;outline-offset:3px}
.foot{margin-top:.95rem;text-align:center;font-family:var(--mono);font-size:.68rem;color:var(--faint);letter-spacing:.04em;animation:rise .5s .45s ease both}
code{font-family:var(--mono);font-size:.85em;color:var(--phos)}
@media (prefers-reduced-motion:reduce){
  *,*::before,*::after{animation:none !important;transition:none !important}
}
</style>
</head><body>
<div class="shell">
  <div class="hero-logo">
    <div class="logo-badge">
      <img src="data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSI4OCIgaGVpZ2h0PSI4OCIgdmlld0JveD0iMCAwIDg4IDg4Ij48cmVjdCB3aWR0aD0iODgiIGhlaWdodD0iODgiIHJ4PSIxOCIgZmlsbD0iIzBhMGEwYSIvPjxwYXRoIGQ9Ik0yMCAyMiBMMjAgNjYgTDQyIDQ0IFoiIGZpbGw9IiNmZmYiLz48dGV4dCB4PSI0NiIgeT0iNTIiIGZvbnQtZmFtaWx5PSJ1aS1zZXJpZixHZW9yZ2lhLHNlcmlmIiBmb250LXNpemU9IjIwIiBmaWxsPSIjZmZmIj5tY3A8L3RleHQ+PHJlY3QgeD0iNDYiIHk9IjU2IiB3aWR0aD0iMjYiIGhlaWdodD0iNCIgcng9IjEiIGZpbGw9IiNmZmYiLz48L3N2Zz4=" alt="Logo termux-mcp" width="88" height="88">
    </div>
    <span class="wordmark">termux-mcp</span>
    <span class="tagline">your device · your rules</span>
  </div>
  <div class="card">
    <div class="scan" aria-hidden="true"></div>
    <div class="chrome" aria-hidden="true"><span class="dot"></span><span class="dot"></span><span class="dot"></span><span class="path">~/termux-mcp/<b>oauth/authorize</b></span></div>
    <div class="badge rise d1">Richiesta di autorizzazione</div>
    <div class="app-row rise d2">
      <div class="logo-wrap">{{LOGO_BLOCK}}</div>
      <div class="app-meta">
        <div class="name">{{APP_NAME}}</div>
        <div class="sub">chiede accesso a questo dispositivo</div>
      </div>
    </div>
    <div class="link rise d2" aria-hidden="true"><span>client</span><span class="wire"></span><span>questo android</span></div>
    <h1 class="rise d3">Autorizza l'accesso<span class="cursor" aria-hidden="true"></span></h1>
    <p class="lead rise d3"><span class="client">{{APP_NAME}}</span> vuole usare i tool su questo Android tramite <strong>termux-mcp</strong>. Qui sotto vedi cosa potrà raggiungere <em>secondo la config attuale</em> del server.</p>
    <p class="section-label rise d4">Permessi effettivi</p>
    <ul class="scopes rise d4">
{{PERMISSION_ROWS}}
    </ul>
    <div class="redirect-box rise d5"><span class="tag">⚠ Verifica il destinatario</span>Dopo l'approvazione il codice verrà inviato a <strong>{{REDIRECT_HOST}}</strong>. Nome e logo sono dichiarati dal client e possono essere imitati: fidati dell'host, non dell'aspetto.</div>
    <form method="POST" action="/oauth/authorize" class="rise d6">
      <input type="hidden" name="client_id" value="{{CLIENT_ID}}">
      <input type="hidden" name="redirect_uri" value="{{REDIRECT_URI}}">
      <input type="hidden" name="state" value="{{STATE}}">
      <input type="hidden" name="code_challenge" value="{{CODE_CHALLENGE}}">
      <input type="hidden" name="code_challenge_method" value="{{CODE_CHALLENGE_METHOD}}">
      <input type="hidden" name="scope" value="{{SCOPE}}">
      <div class="token-box">
        <div class="token-title"><label for="bearer_token">Bearer token</label><span id="tok-req">{{TOKEN_LABEL}}</span></div>
        <p class="token-help" id="token-help">{{TOKEN_HELP}}</p>
        <input class="token-input" id="bearer_token" type="password" name="bearer_token" placeholder="incolla auth.token…" autocomplete="off" spellcheck="false" aria-describedby="token-help" {{TOKEN_ATTR}}>
      </div>
      <div class="actions">
        <button class="deny" type="submit" name="decision" value="deny" formnovalidate>Nega</button>
        <button class="approve" type="submit" name="decision" value="approve">Approva →</button>
      </div>
    </form>
  </div>
  <p class="foot">richiesta da {{APP_NAME}} · token oauth valido 24h · nessun dato lascia il dispositivo prima dell'approvazione</p>
</div>
</body></html>
`

const landingHTML = `<!DOCTYPE html>
<html lang="it"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="light">
<title>termux-mcp · OAuth</title>
<style>
:root{--bg:#f5f5f3;--panel:#ffffff;--line:#111111;--text:#0a0a0a;--muted:#4d4d4d;--phos:#0a0a0a;--amber:#0a0a0a;
--mono:ui-monospace,"SF Mono",SFMono-Regular,Menlo,Consolas,monospace}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:1.5rem;
font-family:ui-sans-serif,system-ui,sans-serif;background:var(--bg);color:var(--text);
background-image:radial-gradient(760px 420px at 85% -10%,rgba(0,0,0,.06),transparent 60%)}
.card{max-width:26rem;background:var(--panel);border:1px solid var(--line);border-radius:6px;padding:1.5rem;
box-shadow:10px 10px 0 #111111;animation:rise .5s ease both;position:relative}
.card::before{content:"";position:absolute;top:-1px;left:-1px;width:14px;height:14px;
border-top:2px solid var(--phos);border-left:2px solid var(--phos)}
@keyframes rise{from{opacity:0;transform:translateY(10px)}to{opacity:1;transform:none}}
.mark{font-family:var(--mono);color:var(--phos);font-weight:700;margin-bottom:1rem}
.mark::before{content:"⌁ ";color:var(--amber)}
h1{font-size:1.25rem;margin:0 0 .75rem;letter-spacing:-.02em}
p{color:var(--muted);line-height:1.55;margin:0 0 .75rem;font-size:.92rem}
code{font-family:var(--mono);color:var(--phos);font-size:.88em}
@media (prefers-reduced-motion:reduce){*{animation:none !important}}
</style></head><body>
<div class="card">
<div style="width:64px;height:64px;border-radius:14px;overflow:hidden;border:1.5px solid #111;background:#0a0a0a;box-shadow:4px 4px 0 #111;margin:0 auto .6rem"><img src="data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSI4OCIgaGVpZ2h0PSI4OCIgdmlld0JveD0iMCAwIDg4IDg4Ij48cmVjdCB3aWR0aD0iODgiIGhlaWdodD0iODgiIHJ4PSIxOCIgZmlsbD0iIzBhMGEwYSIvPjxwYXRoIGQ9Ik0yMCAyMiBMMjAgNjYgTDQyIDQ0IFoiIGZpbGw9IiNmZmYiLz48dGV4dCB4PSI0NiIgeT0iNTIiIGZvbnQtZmFtaWx5PSJ1aS1zZXJpZixHZW9yZ2lhLHNlcmlmIiBmb250LXNpemU9IjIwIiBmaWxsPSIjZmZmIj5tY3A8L3RleHQ+PHJlY3QgeD0iNDYiIHk9IjU2IiB3aWR0aD0iMjYiIGhlaWdodD0iNCIgcng9IjEiIGZpbGw9IiNmZmYiLz48L3N2Zz4=" alt="Logo termux-mcp" width="64" height="64" style="display:block;width:100%;height:100%;object-fit:cover"></div>
<div class="mark" style="text-align:center">termux-mcp</div>
<h1>OAuth pronto</h1>
<p>Dispositivo pronto per client OAuth 2.1 + PKCE (Grok, Claude, Composio, …).</p>
<p>Discovery: <code>/.well-known/oauth-protected-resource</code></p>
<p>I bearer token statici (<code>auth.token</code>) restano validi insieme ai token OAuth. L'approvazione richiede sempre l'<code>auth.token</code> come prova di proprietà.</p>
</div>
</body></html>
`
