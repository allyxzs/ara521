package main

// UI-objeto: prontuário de papel com abas laterais coloridas, pauta,
// furos de fichário e carimbo. Sem CDN, sem fonte externa.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 521 — Saúde Pessoal · Prontuário</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#8fa3ad;background-image:radial-gradient(#7d939f 1px,transparent 1px);background-size:22px 22px;font-family:Georgia,'Times New Roman',serif;color:#274156;padding:28px 12px}
.pasta{max-width:880px;margin:0 auto;position:relative}
.folha{background:#fdfaf0;background-image:repeating-linear-gradient(transparent,transparent 31px,#cfe0ea 32px);border-radius:4px 14px 14px 4px;box-shadow:0 18px 40px rgba(20,40,55,.45);padding:34px 44px 40px 78px;position:relative;min-height:640px}
.furos{position:absolute;left:22px;top:0;bottom:0;width:20px;background-image:radial-gradient(circle at 10px 60px,#8fa3ad 8px,#fdfaf0 9px);background-size:20px 150px;background-repeat:repeat-y}
.margem{position:absolute;left:62px;top:0;bottom:0;width:2px;background:#e8a7a7}
.abas{position:absolute;right:-34px;top:70px;display:flex;flex-direction:column;gap:10px}
.aba{writing-mode:vertical-rl;border:0;cursor:pointer;padding:16px 8px;border-radius:0 10px 10px 0;font-family:inherit;font-size:14px;letter-spacing:2px;color:#fff;box-shadow:3px 3px 8px rgba(0,0,0,.25)}
.aba[data-aba=exames]{background:#2e7d5b}.aba[data-aba=habitos]{background:#38618c}.aba[data-aba=consultas]{background:#b07d2b}
.aba.ativa{transform:translateX(8px);outline:2px solid #fdfaf0}
h1{margin:0;font-size:34px;letter-spacing:1px}.sub{color:#5a6b7a;margin:4px 0 18px;font-style:italic}
.carimbo{position:absolute;top:36px;right:44px;transform:rotate(-9deg);border:3px double #b03a2e;color:#b03a2e;padding:6px 14px;border-radius:6px;font-weight:bold;letter-spacing:2px;text-transform:uppercase;opacity:.85;text-align:center;line-height:1.25}
table{width:100%;border-collapse:collapse;margin:10px 0 20px}
th{text-align:left;border-bottom:2px solid #274156;padding:6px 8px;font-variant:small-caps;letter-spacing:1px}
td{padding:7px 8px;border-bottom:1px dotted #9db4c4}
.dentro{color:#2e7d5b;font-weight:bold}.fora{color:#b03a2e;font-weight:bold}
.barra{height:12px;background:#e7ddc4;border-radius:6px;overflow:hidden;min-width:140px}
.barra i{display:block;height:100%;background:#38618c}
.ressalva{border:2px dashed #b03a2e;background:#fdf3ec;padding:12px 16px;border-radius:8px;margin-top:22px}
form{display:flex;gap:10px;flex-wrap:wrap;align-items:end;margin-top:14px}
label{font-size:13px;display:flex;flex-direction:column;gap:4px}
input{font-family:inherit;font-size:16px;padding:7px 9px;border:1px solid #9db4c4;border-radius:6px;background:#fffdf4;width:130px}
button.calcular{font-family:inherit;background:#274156;color:#fdfaf0;border:0;padding:10px 18px;border-radius:6px;cursor:pointer;font-size:15px}
#resultado-imc{font-size:18px;font-weight:bold}
.secao{display:none}.secao.ativa{display:block}
.rodape{margin-top:26px;color:#8a7a5c;font-size:13px;font-style:italic}
@media(max-width:640px){.folha{padding:26px 18px 34px 52px}.carimbo{position:static;transform:rotate(-3deg);display:inline-block;margin:10px 0}.abas{right:-6px}}
</style></head><body>
<div class="pasta"><div class="folha">
<div class="furos"></div><div class="margem"></div>
<div class="carimbo">Registrado<br>local · 521</div>
<h1>Prontuário pessoal</h1>
<p class="sub">ARA 521 — Saúde Pessoal · exames, hábitos e consultas, guardados só nesta máquina. Dados fictícios de exemplo abaixo.</p>
<p><strong>Paciente:</strong> <span id="paciente">…</span> · <strong>IMC:</strong> <span id="imc">…</span></p>

<section class="secao ativa" id="secao-exames">
<h2>Aba verde — Exames</h2>
<table><thead><tr><th>Exame</th><th>Valor</th><th>Faixa informada</th><th>Situação</th></tr></thead>
<tbody id="corpo-exames"></tbody></table>
<p id="fora"></p>
</section>

<section class="secao" id="secao-habitos">
<h2>Aba azul — Hábitos da semana</h2>
<table><thead><tr><th>Hábito</th><th>Dias</th><th>Adesão</th><th></th></tr></thead>
<tbody id="corpo-habitos"></tbody></table>
<p id="adesao-media"></p>
</section>

<section class="secao" id="secao-consultas">
<h2>Aba ocre — Consultas</h2>
<p id="proxima"></p>
<form id="form-imc">
<label>Peso (kg)<input id="peso" type="number" step="0.1" value="72.5" required></label>
<label>Altura (m)<input id="altura" type="number" step="0.01" value="1.72" required></label>
<button class="calcular" type="submit">Calcular IMC</button>
<span id="resultado-imc" aria-live="polite"></span>
</form>
<p>IMC é referência populacional estatística — não é diagnóstico individual.</p>
</section>

<div class="ressalva"><strong>Ressalva:</strong> <span id="ressalva"></span></div>
<p class="rodape">Folha gerada localmente pelo ARA 521 · 127.0.0.1:5210 · nenhum dado sai da máquina.</p>
<div class="abas">
<button class="aba ativa" data-aba="exames">EXAMES</button>
<button class="aba" data-aba="habitos">HÁBITOS</button>
<button class="aba" data-aba="consultas">CONSULTAS</button>
</div>
</div></div>
<script>
document.querySelectorAll('.aba').forEach(function(b){b.addEventListener('click',function(){
  document.querySelectorAll('.aba').forEach(function(x){x.classList.toggle('ativa',x===b)});
  document.querySelectorAll('.secao').forEach(function(s){s.classList.toggle('ativa',s.id==='secao-'+b.dataset.aba)});
})});
fetch('/api/demo').then(function(r){return r.json()}).then(function(d){
  document.getElementById('paciente').textContent=d.paciente;
  document.getElementById('imc').textContent=d.imc.toFixed(1).replace('.',',')+' (faixa '+d.imcFaixa+')';
  document.getElementById('corpo-exames').innerHTML=d.exames.map(function(e){
    var cls=e.situacao==='dentro'?'dentro':'fora';
    return '<tr><td>'+e.nome+'</td><td>'+e.valor+' '+e.unidade+'</td><td>'+e.min+'–'+e.max+' '+e.unidade+'</td><td class="'+cls+'">'+e.situacao+(e.desvio?' (desvio '+e.desvio+')':'')+'</td></tr>';
  }).join('');
  document.getElementById('fora').textContent='Fora da faixa informada: '+d.foraDaFaixa+' de '+d.exames.length+' — leve ao profissional que acompanha você.';
  document.getElementById('corpo-habitos').innerHTML=d.habitos.map(function(h){
    return '<tr><td>'+h.nome+'<br><small>'+h.meta+'</small></td><td>'+h.feitos+'/'+h.dias+'</td><td>'+h.adesao.toFixed(1).replace('.',',')+'%</td><td><div class="barra"><i style="width:'+h.adesao+'%"></i></div></td></tr>';
  }).join('');
  document.getElementById('adesao-media').textContent='Adesão média: '+d.adesaoMedia.toFixed(1).replace('.',',')+'%';
  if(d.proximaConsulta){var c=d.proximaConsulta;
    document.getElementById('proxima').textContent='Próxima consulta: '+c.especialidade+' em '+c.data+' ('+c.local+'), daqui a '+c.diasAte+' dias.';}
  document.getElementById('ressalva').textContent=d.ressalva;
});
document.getElementById('form-imc').addEventListener('submit',function(ev){
  ev.preventDefault();
  fetch('/api/imc',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({
    pesoKg:parseFloat(document.getElementById('peso').value),
    alturaM:parseFloat(document.getElementById('altura').value)})})
  .then(function(r){return r.json()}).then(function(d){
    document.getElementById('resultado-imc').textContent=d.erro?d.erro:('IMC '+d.imc.toFixed(1).replace('.',',')+' · faixa '+d.faixa);
  });
});
</script></body></html>
`
