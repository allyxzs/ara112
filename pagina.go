// pagina.go — UI do ARA 112: escuro avermelhado sutil, vidro,
// neon vermelho, cartão de erro como herói e diagnóstico guiado
// passo a passo (checklist com progresso).
package main

import "fmt"

func paginaHTML(d demoDados) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 112 · Depuração Sem Medo</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#fef2f2;min-height:100vh;
background:radial-gradient(860px 480px at 88%% -10%%,#dc262644,transparent),
radial-gradient(640px 400px at -10%% 40%%,#7f1d1d55,transparent),#140707}
header{max-width:1120px;margin:0 auto;padding:34px 22px 4px}
h1{margin:0;font-size:clamp(34px,5vw,56px);letter-spacing:-1px}
h1 .neon{background:linear-gradient(90deg,#f87171,#ef4444);-webkit-background-clip:text;
background-clip:text;color:transparent}
.sub{color:#fecaca;max-width:650px;line-height:1.55}
nav{display:flex;gap:8px;flex-wrap:wrap;margin:18px 0}
nav a{color:#fee2e2;text-decoration:none;padding:8px 16px;border-radius:999px;
background:#ffffff10;border:1px solid #ffffff26}
nav a:hover{border-color:#f87171}
main{max-width:1120px;margin:0 auto;padding:8px 22px 44px;display:grid;gap:18px}
.pilula{display:inline-block;padding:4px 12px;border-radius:999px;background:#dc262633;
color:#fecaca;font-size:12px}
.erro-heroi{border-radius:26px;padding:26px;background:linear-gradient(135deg,#450a0acc,#1c0a0aee);
border:1px solid #ef444488;box-shadow:0 24px 60px #dc262633}
.erro-heroi code{display:block;font-family:ui-monospace,monospace;font-size:clamp(15px,2.4vw,21px);
line-height:1.6;color:#fca5a5;word-break:break-word}
.numeros{display:grid;grid-template-columns:repeat(3,1fr);gap:14px}
@media(max-width:820px){.numeros{grid-template-columns:1fr}.palco{grid-template-columns:1fr!important}}
.numero{border-radius:22px;padding:20px;background:#ffffff0a;border:1px solid #ffffff1f}
.numero b{display:block;font-size:50px;line-height:1;color:#f87171}
.numero span{font-size:12px;color:#fca5a5;text-transform:uppercase;letter-spacing:1px}
.palco{display:grid;grid-template-columns:1fr 1fr;gap:18px}
.painel{border-radius:26px;padding:24px;background:#ffffff08;border:1px solid #ffffff20;
backdrop-filter:blur(12px)}
label{display:block;margin:14px 0 6px;color:#fecaca;font-size:14px}
textarea,input{width:100%%;padding:12px 14px;border-radius:14px;border:1px solid #ffffff2b;
background:#1c0a0a;color:#fef2f2;font:inherit}
textarea{font-family:ui-monospace,monospace;font-size:13.5px;min-height:86px}
button.acao{margin-top:18px;background:#ef4444;color:#fff;border:0;border-radius:999px;
padding:13px 28px;font:inherit;font-weight:800;cursor:pointer}
button.acao:hover{background:#f87171}
.causa{border-left:4px solid #ef4444;background:#ffffff08;border-radius:0 14px 14px 0;
padding:12px 16px;margin:10px 0;line-height:1.55}
.causa .pts{color:#f87171;font-weight:800}
.passo{display:flex;gap:14px;align-items:flex-start;border-radius:18px;padding:16px;
background:#ffffff07;border:1px solid #ffffff18;margin:10px 0;cursor:pointer}
.passo input{width:auto;margin-top:4px;accent-color:#ef4444;transform:scale(1.35)}
.passo.feito{opacity:.55}.passo.feito h3{text-decoration:line-through}
.passo h3{margin:0 0 4px;font-size:16px}.passo p{margin:0;color:#fecaca;font-size:14px;line-height:1.55}
.passo .ordem{font-size:26px;font-weight:800;color:#f87171;line-height:1}
.barra{height:14px;border-radius:999px;background:#ffffff18;overflow:hidden;margin:14px 0}
.barra i{display:block;height:100%%;width:0;background:linear-gradient(90deg,#b91c1c,#f87171);
transition:width .4s ease}
footer{color:#fca5a5;font-size:13px;text-align:center;padding:0 20px 30px}
</style></head><body>
<header>
<span class="pilula">ARA 112 · Fundamentos &amp; Aprendizado · 127.0.0.1:1120</span>
<h1>Depuração <span class="neon">Sem Medo</span></h1>
<p class="sub">Ler erros, isolar causas e corrigir com método. Cole a
mensagem que te assustou: ela vira categoria, causas prováveis
ranqueadas e um roteiro passo a passo para marcar conforme avança.</p>
<nav><a href="#diagnostico">Diagnóstico</a><a href="#metodo">Método guiado</a><a href="/api/demo">API demo</a></nav>
</header>
<main>
<section class="erro-heroi" aria-label="Cartão de erro de exemplo">
<span class="pilula">o erro da demo</span>
<code style="margin-top:14px">%s</code>
<p style="color:#fecaca;line-height:1.6">%s</p>
</section>
<section class="numeros">
<div class="numero"><b id="n-severidade">%d/5</b><span>severidade (%s)</span></div>
<div class="numero"><b id="n-confianca">%d</b><span>padrões que casaram</span></div>
<div class="numero"><b id="n-progresso">0%%</b><span>do método guiado</span></div>
</section>
<section class="palco" id="diagnostico">
<div class="painel">
<h2 style="margin-top:0">Seu erro</h2>
<label for="mensagem">Mensagem de erro</label>
<textarea id="mensagem">%s</textarea>
<label for="contexto">Contexto (quando acontece, o que mudou)</label>
<input id="contexto" value="%s">
<button class="acao" id="diagnosticar">Diagnosticar</button>
<div id="causas" style="margin-top:10px"></div>
</div>
<div class="painel" id="metodo">
<h2 style="margin-top:0">Método guiado</h2>
<div class="barra"><i id="barra"></i></div>
<p id="proximo" style="color:#fecaca"></p>
<div id="passos"></div>
</div>
</section>
</main>
<footer>Local e privado: 127.0.0.1:1120, zero dependências, nada sai da máquina.</footer>
<script>
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
let passosAtuais=[];
function desenharPassos(feitos){
 $('passos').innerHTML=passosAtuais.map(p=>
  '<label class="passo'+(feitos.includes(p.id)?' feito':'')+'">'+
  '<span class="ordem">'+p.ordem+'</span>'+
  '<input type="checkbox" data-id="'+p.id+'"'+(feitos.includes(p.id)?' checked':'')+'>'+
  '<span><h3>'+esc(p.titulo)+'</h3><p>'+esc(p.detalhe)+'</p></span></label>').join('');
 document.querySelectorAll('#passos input').forEach(c=>
  c.addEventListener('change',atualizarProgresso));
}
async function chamar(feitos){
 const r=await fetch('/api/diagnosticar',{method:'POST',
  headers:{'content-type':'application/json'},
  body:JSON.stringify({mensagem:$('mensagem').value,contexto:$('contexto').value,
   passosFeitos:feitos})});
 return r.json();
}
async function atualizarProgresso(){
 const feitos=[...document.querySelectorAll('#passos input:checked')].map(c=>c.dataset.id);
 const d=await chamar(feitos);
 if(!d.ok)return;
 desenharPassos(feitos);
 $('barra').style.width=d.progresso.percentual+'%%';
 $('n-progresso').textContent=d.progresso.percentual+'%%';
 $('proximo').textContent=d.progresso.pronto?
  '✅ Método completo: bug corrigido e travado com teste.':
  'Próximo passo: '+d.progresso.proximo+' ('+d.progresso.feitos+'/'+d.progresso.total+')';
}
async function diagnosticar(){
 const d=await chamar([]);
 if(!d.ok){$('causas').innerHTML='<p>⚠️ '+esc(d.erro)+'</p>';return;}
 const g=d.diagnostico;
 $('n-severidade').textContent=g.severidade+'/5';
 $('n-confianca').textContent=g.confianca;
 $('causas').innerHTML='<h3>'+esc(g.nome)+'</h3><p style="color:#fecaca">'+esc(g.resumo)+'</p>'+
  g.causas.map(c=>'<div class="causa"><span class="pts">'+c.pontos+' pts</span> '+
   esc(c.texto)+'</div>').join('');
 passosAtuais=g.passos;
 desenharPassos([]);
 atualizarProgresso();
}
$('diagnosticar').addEventListener('click',diagnosticar);
diagnosticar();
</script></body></html>
`, mensagemDemo, d.Diagnostico.Resumo, d.Diagnostico.Severidade, d.Diagnostico.Rotulo,
		d.Diagnostico.Confianca, mensagemDemo, contextoDemo)
}
