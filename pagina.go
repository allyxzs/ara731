package main

// paginaHTML é a peneira de garimpo: aro de madeira, malha, pepitas douradas
// (colunas, tamanho = nota) e cascalho cinza (anomalias) ao lado do rio.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 731 — Qualidade de Dados</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3d2410;
 background:linear-gradient(180deg,#bfe0e8 0,#7fb6c4 34%,#5d93a5 55%,#c9b183 56%,#a98a58 100%);min-height:100vh}
header{padding:20px 28px 4px}
h1{margin:0;font-size:34px;letter-spacing:.5px;text-shadow:0 1px 0 #ffffff88}
h1 small{display:block;font-size:16px;font-weight:normal;font-style:italic;color:#23424e}
main{display:flex;gap:26px;flex-wrap:wrap;padding:14px 28px 30px;align-items:flex-start}
.rio{flex:1 1 480px;min-width:340px}
.peneira{position:relative;width:min(520px,92vw);aspect-ratio:1;margin:8px auto;
 border-radius:50%;border:26px solid #7a4a21;
 box-shadow:inset 0 0 0 6px #5d3715,inset 0 18px 40px #00000055,0 22px 34px #00000055;
 background:
  repeating-linear-gradient(0deg,transparent 0 17px,#9c7c46 17px 19px),
  repeating-linear-gradient(90deg,transparent 0 17px,#9c7c46 17px 19px),
  radial-gradient(circle at 50% 42%,#e8dcc0,#c9b183)}
.peneira{background-color:#e2d2ac}
.peneira.sacudindo{animation:sacode .45s ease-in-out 3}
@keyframes sacode{0%,100%{transform:translateX(0) rotate(0)}25%{transform:translateX(-13px) rotate(-2.4deg)}75%{transform:translateX(13px) rotate(2.4deg)}}
.pepita{position:absolute;border-radius:46% 54% 52% 48%/58% 44% 56% 42%;
 background:radial-gradient(circle at 34% 30%,#ffe89a,#e7b62c 55%,#a97808);
 border:2px solid #7a5606;box-shadow:0 4px 8px #00000066;display:flex;
 align-items:center;justify-content:center;text-align:center;padding:4px;
 font-size:13px;font-weight:bold;color:#4a3200;cursor:pointer;transition:transform .2s}
.pepita:hover{transform:scale(1.12) rotate(-3deg)}
.pepita.fraca{background:radial-gradient(circle at 34% 30%,#d8d2c4,#9a9282 55%,#6e6759);border-color:#4c463c;color:#2e2a22}
.cascalho{position:absolute;width:22px;height:16px;background:#7d7668;border:2px solid #55504a;
 border-radius:38% 62% 55% 45%;box-shadow:0 3px 5px #00000055}
.legenda{text-align:center;font-style:italic;color:#17333d;margin-top:10px}
.caderno{flex:1 1 380px;min-width:320px;background:repeating-linear-gradient(180deg,#fdf6df 0 27px,#e8dcbb 27px 28px);
 border:1px solid #b39b62;border-radius:4px 14px 14px 4px;box-shadow:6px 8px 20px #00000044;padding:18px 22px}
.caderno h2{margin:2px 0 8px;font-size:22px;border-bottom:2px solid #7a4a21;padding-bottom:5px}
.nota{font-size:44px;font-weight:bold;color:#8a6208}
table{width:100%;border-collapse:collapse;font-size:14px}
td,th{padding:3px 4px;text-align:right}td:first-child,th:first-child{text-align:left}
#anomalias{font-size:13.5px;max-height:230px;overflow:auto;padding-left:18px}
#anomalias li{margin:3px 0}
textarea{width:100%;height:96px;font-family:ui-monospace,monospace;font-size:12px;
 background:#fffdf4;border:1px solid #b39b62;border-radius:6px;padding:8px}
button{font-family:inherit;font-size:16px;cursor:pointer;border-radius:999px;
 border:2px solid #5d3715;background:linear-gradient(180deg,#e7b62c,#c08f12);
 color:#3d2800;padding:8px 18px;margin:8px 8px 0 0;box-shadow:0 3px 0 #5d3715}
button:active{transform:translateY(2px);box-shadow:none}
footer{padding:0 28px 22px;font-style:italic;color:#17333d}
</style></head><body>
<header><h1>🪣 ARA 731 — Qualidade de Dados
<small>peneira de garimpo: pepitas de um lado, cascalho (anomalias) do outro — tudo local</small></h1></header>
<main>
<section class="rio">
 <div class="peneira" id="peneira" aria-label="Peneira com pepitas por coluna"></div>
 <p class="legenda" id="legenda">carregando a demo…</p>
 <p style="text-align:center"><button id="sacudir">Sacudir a peneira</button>
 <button id="demo">Voltar à demo</button></p>
</section>
<section class="caderno">
 <h2>Caderno do garimpeiro</h2>
 <p>Nota geral <span class="nota" id="nota">–</span><span>/100</span>
 <span id="resumo"></span></p>
 <table><thead><tr><th>coluna</th><th>tipo</th><th>nulos</th><th>form✗</th><th>outIQR</th><th>nota</th></tr></thead>
 <tbody id="colunas"></tbody></table>
 <h2 style="margin-top:16px">Cascalho separado</h2>
 <ul id="anomalias"></ul>
 <h2 style="margin-top:16px">Peneirar seu CSV</h2>
 <textarea id="csv" placeholder="cole aqui o CSV (com cabeçalho)…"></textarea>
 <button id="analisar">Analisar</button>
 <input type="file" id="arquivo" accept=".csv,text/csv">
 <p id="erro" style="color:#8d1f1f"></p>
</section>
</main>
<footer>Local e privado: o CSV é analisado neste computador (127.0.0.1) e nada é enviado para a nuvem.</footer>
<script>
const $=id=>document.getElementById(id);
function desenhar(rel){
 $('nota').textContent=rel.nota_geral.toFixed(1);
 $('resumo').textContent='· '+rel.linhas+' linhas × '+rel.total_colunas+' colunas · '+
   rel.duplicatas+' duplicata(s) · '+rel.total_anomalias+' anomalia(s)';
 $('colunas').innerHTML=rel.colunas.map(c=>'<tr><td>'+c.nome+'</td><td>'+c.tipo+
  '</td><td>'+c.nulos+'</td><td>'+c.formato_invalido+'</td><td>'+c.outliers_iqr+
  '</td><td><b>'+c.nota.toFixed(1)+'</b></td></tr>').join('');
 $('anomalias').innerHTML=rel.anomalias.length?rel.anomalias.map(a=>
  '<li><b>'+a.tipo+'</b> linha '+a.linha+(a.coluna?' · '+a.coluna:'')+
  (a.valor?' “'+a.valor+'”':'')+' — '+a.detalhe+'</li>').join(''):'<li>só pepitas ✨</li>';
 const p=$('peneira');p.innerHTML='';
 const n=rel.colunas.length;
 rel.colunas.forEach((c,i)=>{
  const ang=(i/n)*Math.PI*2-Math.PI/2, raio=n>1?31:0;
  const tam=58+c.nota*0.62, d=document.createElement('div');
  d.className='pepita'+(c.nota<88?' fraca':'');
  d.style.width=d.style.height=tam+'px';
  d.style.left='calc('+(50+Math.cos(ang)*raio)+'% - '+tam/2+'px)';
  d.style.top='calc('+(50+Math.sin(ang)*raio)+'% - '+tam/2+'px)';
  d.textContent=c.nome+' '+c.nota.toFixed(1);
  d.title=c.nome+': completude '+c.completude+'%, unicidade '+c.unicidade+'%';
  d.onclick=()=>{$('legenda').textContent=d.title+' · nota '+c.nota.toFixed(1)+'/100';};
  p.appendChild(d);
 });
 rel.anomalias.slice(0,26).forEach((a,i)=>{
  const ang=i*2.39996, raio=13+(i%5)*6.5, d=document.createElement('div');
  d.className='cascalho';d.title=a.tipo+' linha '+a.linha;
  d.style.left='calc('+(50+Math.cos(ang)*raio)+'% - 11px)';
  d.style.top='calc('+(50+Math.sin(ang)*raio)+'% - 8px)';
  d.style.transform='rotate('+(i*37%70-35)+'deg)';
  p.appendChild(d);
 });
 $('legenda').textContent='pepita maior = coluna melhor · pedrinhas cinzas = anomalias · clique numa pepita';
}
async function carregarDemo(){const r=await fetch('/api/demo');desenhar(await r.json());}
$('demo').onclick=carregarDemo;
$('sacudir').onclick=()=>{const p=$('peneira');p.classList.remove('sacudindo');
 void p.offsetWidth;p.classList.add('sacudindo');};
$('analisar').onclick=async()=>{
 $('erro').textContent='';
 const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'text/csv'},body:$('csv').value});
 const j=await r.json();
 if(!r.ok){$('erro').textContent=j.erro||'erro ao analisar';return;}
 desenhar(j);$('sacudir').click();
};
$('arquivo').onchange=async e=>{const f=e.target.files[0];if(!f)return;
 $('csv').value=await f.text();$('analisar').click();};
carregarDemo();
</script></body></html>
`
