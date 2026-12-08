(function(){
var PH="Tu Texto Aquí";
var sz=22;
var FKEY="fontgen_favs";
var favs=(function(){try{var v=JSON.parse(localStorage.getItem(FKEY)||"[]");return Array.isArray(v)?v:[];}catch(e){return[];}})();
function saveFavs(){try{localStorage.setItem(FKEY,JSON.stringify(favs));}catch(e){}}
var tmr=null;

function G(id){return document.getElementById(id);}
function T(){return(G('inp').value||'').trim()||PH;}

function cv(t,lo,up){
  var la=[...lo],ua=[...up];
  return[...t].map(function(c){
    var li='abcdefghijklmnopqrstuvwxyz'.indexOf(c);
    var ui='ABCDEFGHIJKLMNOPQRSTUVWXYZ'.indexOf(c);
    if(li>=0)return la[li]||c;
    if(ui>=0)return ua[ui]||c;
    return c;
  }).join('');
}
function cm(t,m){
  return[...t].map(function(c){
    return m[c]!==undefined?m[c]:m[c.toLowerCase()]!==undefined?m[c.toLowerCase()]:c;
  }).join('');
}

var F={
  cu:function(t){return cv(t,'𝒶𝒷𝒸𝒹𝑒𝒻𝑔𝒽𝒾𝒿𝓀𝓁𝓂𝓃𝑜𝓅𝓆𝓇𝓈𝓉𝓊𝓋𝓌𝓍𝓎𝓏','𝒜𝐵𝒞𝒟𝐸𝐹𝒢𝐻𝐼𝒥𝒦𝐿𝑀𝒩𝒪𝒫𝒬𝑅𝒮𝒯𝒰𝒱𝒲𝒳𝒴𝒵');},
  bs:function(t){return cv(t,'𝓪𝓫𝓬𝓭𝓮𝓯𝓰𝓱𝓲𝓳𝓴𝓵𝓶𝓷𝓸𝓹𝓺𝓻𝓼𝓽𝓾𝓿𝔀𝔁𝔂𝔃','𝓐𝓑𝓒𝓓𝓔𝓕𝓖𝓗𝓘𝓙𝓚𝓛𝓜𝓝𝓞𝓟𝓠𝓡𝓢𝓣𝓤𝓥𝓦𝓧𝓨𝓩');},
  it:function(t){return cv(t,'𝑎𝑏𝑐𝑑𝑒𝑓𝑔ℎ𝑖𝑗𝑘𝑙𝑚𝑛𝑜𝑝𝑞𝑟𝑠𝑡𝑢𝑣𝑤𝑥𝑦𝑧','𝐴𝐵𝐶𝐷𝐸𝐹𝐺𝐻𝐼𝐽𝐾𝐿𝑀𝑁𝑂𝑃𝑄𝑅𝑆𝑇𝑈𝑉𝑊𝑋𝑌𝑍');},
  bi:function(t){return cv(t,'𝒂𝒃𝒄𝒅𝒆𝒇𝒈𝒉𝒊𝒋𝒌𝒍𝒎𝒏𝒐𝒑𝒒𝒓𝒔𝒕𝒖𝒗𝒘𝒙𝒚𝒛','𝑨𝑩𝑪𝑫𝑬𝑭𝑮𝑯𝑰𝑱𝑲𝑳𝑴𝑵𝑶𝑷𝑸𝑹𝑺𝑻𝑼𝑽𝑾𝑿𝒀𝒁');},
  bo:function(t){return cv(t,'𝐚𝐛𝐜𝐝𝐞𝐟𝐠𝐡𝐢𝐣𝐤𝐥𝐦𝐧𝐨𝐩𝐪𝐫𝐬𝐭𝐮𝐯𝐰𝐱𝐲𝐳','𝐀𝐁𝐂𝐃𝐄𝐅𝐆𝐇𝐈𝐉𝐊𝐋𝐌𝐍𝐎𝐏𝐐𝐑𝐒𝐓𝐔𝐕𝐖𝐗𝐘𝐙');},
  sb:function(t){return cv(t,'𝗮𝗯𝗰𝗱𝗲𝗳𝗴𝗵𝗶𝗷𝗸𝗹𝗺𝗻𝗼𝗽𝗾𝗿𝘀𝘁𝘂𝘃𝘄𝘅𝘆𝘇','𝗔𝗕𝗖𝗗𝗘𝗙𝗚𝗛𝗜𝗝𝗞𝗟𝗠𝗡𝗢𝗣𝗤𝗥𝗦𝗧𝗨𝗩𝗪𝗫𝗬𝗭');},
  sbi:function(t){return cv(t,'𝙖𝙗𝙘𝙙𝙚𝙛𝙜𝙝𝙞𝙟𝙠𝙡𝙢𝙣𝙤𝙥𝙦𝙧𝙨𝙩𝙪𝙫𝙬𝙭𝙮𝙯','𝘼𝘽𝘾𝘿𝙀𝙁𝙂𝙃𝙄𝙅𝙆𝙇𝙈𝙉𝙊𝙋𝙌𝙍𝙎𝙏𝙐𝙑𝙒𝙓𝙔𝙕');},
  ss:function(t){return cv(t,'𝖺𝖻𝖼𝖽𝖾𝖿𝗀𝗁𝗂𝗃𝗄𝗅𝗆𝗇𝗈𝗉𝗊𝗋𝗌𝗍𝗎𝗏𝗐𝗑𝗒𝗓','𝖠𝖡𝖢𝖣𝖤𝖥𝖦𝖧𝖨𝖩𝖪𝖫𝖬𝖭𝖮𝖯𝖰𝖱𝖲𝖳𝖴𝖵𝖶𝖷𝖸𝖹');},
  mn:function(t){return cv(t,'𝚊𝚋𝚌𝚍𝚎𝚏𝚐𝚑𝚒𝚓𝚔𝚕𝚖𝚗𝚘𝚙𝚚𝚛𝚜𝚝𝚞𝚟𝚠𝚡𝚢𝚣','𝙰𝙱𝙲𝙳𝙴𝙵𝙶𝙷𝙸𝙹𝙺𝙻𝙼𝙽𝙾𝙿𝚀𝚁𝚂𝚃𝚄𝚅𝚆𝚇𝚈𝚉');},
  fr:function(t){return cm(t,{a:'𝔞',b:'𝔟',c:'𝔠',d:'𝔡',e:'𝔢',f:'𝔣',g:'𝔤',h:'𝔥',i:'𝔦',j:'𝔧',k:'𝔨',l:'𝔩',m:'𝔪',n:'𝔫',o:'𝔬',p:'𝔭',q:'𝔮',r:'𝔯',s:'𝔰',t:'𝔱',u:'𝔲',v:'𝔳',w:'𝔴',x:'𝔵',y:'𝔶',z:'𝔷',A:'𝔄',B:'𝔅',C:'ℭ',D:'𝔇',E:'𝔈',F:'𝔉',G:'𝔊',H:'ℌ',I:'ℑ',J:'𝔍',K:'𝔎',L:'𝔏',M:'𝔐',N:'𝔑',O:'𝔒',P:'𝔓',Q:'𝔔',R:'ℜ',S:'𝔖',T:'𝔗',U:'𝔘',V:'𝔙',W:'𝔚',X:'𝔛',Y:'𝔜',Z:'ℨ'});},
  oe:function(t){return cv(t,'𝖆𝖇𝖈𝖉𝖊𝖋𝖌𝖍𝖎𝖏𝖐𝖑𝖒𝖓𝖔𝖕𝖖𝖗𝖘𝖙𝖚𝖛𝖜𝖝𝖞𝖟','𝕬𝕭𝕮𝕯𝕰𝕱𝕲𝕳𝕴𝕵𝕶𝕷𝕸𝕹𝕺𝕻𝕼𝕽𝕾𝕿𝖀𝖁𝖂𝖃𝖄𝖅');},
  ds:function(t){return cv(t,'𝕒𝕓𝕔𝕕𝕖𝕗𝕘𝕙𝕚𝕛𝕜𝕝𝕞𝕟𝕠𝕡𝕢𝕣𝕤𝕥𝕦𝕧𝕨𝕩𝕪𝕫','𝔸𝔹ℂ𝔻𝔼𝔽𝔾ℍ𝕀𝕁𝕂𝕃𝕄ℕ𝕆ℙℚℝ𝕊𝕋𝕌𝕍𝕎𝕏𝕐ℤ');},
  bu:function(t){return cm(t,{a:'ⓐ',b:'ⓑ',c:'ⓒ',d:'ⓓ',e:'ⓔ',f:'ⓕ',g:'ⓖ',h:'ⓗ',i:'ⓘ',j:'ⓙ',k:'ⓚ',l:'ⓛ',m:'ⓜ',n:'ⓝ',o:'ⓞ',p:'ⓟ',q:'ⓠ',r:'ⓡ',s:'ⓢ',t:'ⓣ',u:'ⓤ',v:'ⓥ',w:'ⓦ',x:'ⓧ',y:'ⓨ',z:'ⓩ',A:'Ⓐ',B:'Ⓑ',C:'Ⓒ',D:'Ⓓ',E:'Ⓔ',F:'Ⓕ',G:'Ⓖ',H:'Ⓗ',I:'Ⓘ',J:'Ⓙ',K:'Ⓚ',L:'Ⓛ',M:'Ⓜ',N:'Ⓝ',O:'Ⓞ',P:'Ⓟ',Q:'Ⓠ',R:'Ⓡ',S:'Ⓢ',T:'Ⓣ',U:'Ⓤ',V:'Ⓥ',W:'Ⓦ',X:'Ⓧ',Y:'Ⓨ',Z:'Ⓩ'});},
  bb:function(t){return cm(t,{a:'🅐',b:'🅑',c:'🅒',d:'🅓',e:'🅔',f:'🅕',g:'🅖',h:'🅗',i:'🅘',j:'🅙',k:'🅚',l:'🅛',m:'🅜',n:'🅝',o:'🅞',p:'🅟',q:'🅠',r:'🅡',s:'🅢',t:'🅣',u:'🅤',v:'🅥',w:'🅦',x:'🅧',y:'🅨',z:'🅩',A:'🅐',B:'🅑',C:'🅒',D:'🅓',E:'🅔',F:'🅕',G:'🅖',H:'🅗',I:'🅘',J:'🅙',K:'🅚',L:'🅛',M:'🅜',N:'🅝',O:'🅞',P:'🅟',Q:'🅠',R:'🅡',S:'🅢',T:'🅣',U:'🅤',V:'🅥',W:'🅦',X:'🅧',Y:'🅨',Z:'🅩'});},
  sq:function(t){return cm(t,{a:'🄰',b:'🄱',c:'🄲',d:'🄳',e:'🄴',f:'🄵',g:'🄶',h:'🄷',i:'🄸',j:'🄹',k:'🄺',l:'🄻',m:'🄼',n:'🄽',o:'🄾',p:'🄿',q:'🅀',r:'🅁',s:'🅂',t:'🅃',u:'🅄',v:'🅅',w:'🅆',x:'🅇',y:'🅈',z:'🅉',A:'🄰',B:'🄱',C:'🄲',D:'🄳',E:'🄴',F:'🄵',G:'🄶',H:'🄷',I:'🄸',J:'🄹',K:'🄺',L:'🄻',M:'🄼',N:'🄽',O:'🄾',P:'🄿',Q:'🅀',R:'🅁',S:'🅂',T:'🅃',U:'🅄',V:'🅅',W:'🅆',X:'🅇',Y:'🅈',Z:'🅉'});},
  dq:function(t){return cm(t,{a:'🅰',b:'🅱',c:'🅲',d:'🅳',e:'🅴',f:'🅵',g:'🅶',h:'🅷',i:'🅸',j:'🅹',k:'🅺',l:'🅻',m:'🅼',n:'🅽',o:'🅾',p:'🅿',q:'🆀',r:'🆁',s:'🆂',t:'🆃',u:'🆄',v:'🆅',w:'🆆',x:'🆇',y:'🆈',z:'🆉',A:'🅰',B:'🅱',C:'🅲',D:'🅳',E:'🅴',F:'🅵',G:'🅶',H:'🅷',I:'🅸',J:'🅹',K:'🅺',L:'🅻',M:'🅼',N:'🅽',O:'🅾',P:'🅿',Q:'🆀',R:'🆁',S:'🆂',T:'🆃',U:'🆄',V:'🆅',W:'🆆',X:'🆇',Y:'🆈',Z:'🆉'});},
  sc:function(t){return cm(t,{a:'ᴀ',b:'ʙ',c:'ᴄ',d:'ᴅ',e:'ᴇ',f:'ꜰ',g:'ɢ',h:'ʜ',i:'ɪ',j:'ᴊ',k:'ᴋ',l:'ʟ',m:'ᴍ',n:'ɴ',o:'ᴏ',p:'ᴘ',r:'ʀ',s:'ꜱ',t:'ᴛ',u:'ᴜ',v:'ᴠ',w:'ᴡ',y:'ʏ',z:'ᴢ'});},
  wi:function(t){return[...t].map(function(c){var n=c.charCodeAt(0);return(n>=33&&n<=126)?String.fromCodePoint(n+65248):c;}).join('');},
  up:function(t){var m={a:'ɐ',b:'q',c:'ɔ',d:'p',e:'ǝ',f:'ɟ',g:'ƃ',h:'ɥ',i:'ᴉ',j:'ɾ',k:'ʞ',l:'ʅ',m:'ɯ',n:'u',o:'o',p:'d',r:'ɹ',s:'s',t:'ʇ',u:'n',v:'ʌ',w:'ʍ',x:'x',y:'ʎ',z:'z',' ':' '};return[...t].map(function(c){return m[c.toLowerCase()]||c;}).reverse().join('');},
  sm:function(t){return cm(t,{a:'ą',b:'ҍ',c:'ƈ',d:'ɖ',e:'ɛ',f:'ʄ',g:'ɠ',h:'ɦ',i:'ı',j:'ʝ',k:'ƙ',l:'ʟ',m:'ʍ',n:'ŋ',o:'ơ',r:'ʀ',s:'ʂ',t:'ƭ',u:'ų',v:'ʋ',w:'ῳ',y:'ყ',z:'ʑ'});},
  ur:function(t){return cm(t,{a:'α',b:'в',c:'¢',d:'∂',e:'є',f:'ƒ',h:'н',i:'ι',k:'к',l:'ℓ',m:'м',n:'η',o:'σ',p:'ρ',r:'я',s:'ѕ',t:'т',u:'υ',v:'ν',w:'ω',x:'χ',y:'γ'});},
  ea:function(t){return cm(t,{a:'ㄚ',b:'乃',c:'匚',d:'ᗪ',e:'乇',f:'千',g:'Ꮆ',h:'卄',i:'丨',k:'Ҝ',l:'ㄥ',m:'爪',n:'几',o:'ㄖ',p:'卩',r:'尺',s:'丂',t:'ㄒ',u:'ㄩ',v:'ᐯ',w:'山',x:'乂',y:'ㄚ',z:'乙'});},
  tn:function(t){return cm(t,{a:'ᵃ',b:'ᵇ',c:'ᶜ',d:'ᵈ',e:'ᵉ',f:'ᶠ',g:'ᵍ',h:'ʰ',i:'ⁱ',j:'ʲ',k:'ᵏ',l:'ˡ',m:'ᵐ',n:'ⁿ',o:'ᵒ',p:'ᵖ',r:'ʳ',s:'ˢ',t:'ᵗ',u:'ᵘ',v:'ᵛ',w:'ʷ',x:'ˣ',y:'ʸ',z:'ᶻ'});},
  md:function(t){return cm(t,{a:'ą',b:'ҍ',c:'ç',d:'ժ',e:'ҽ',f:'ƒ',g:'ց',h:'հ',i:'ì',j:'ʝ',k:'κ',l:'ʟ',m:'ɱ',n:'ղ',o:'օ',r:'ɾ',s:'ʂ',t:'է',u:'մ',v:'ѵ',w:'ա',x:'×',y:'վ',z:'ʐ'});},
  vt:function(t){return cm(t,{a:'ꋬ',b:'ꌃ',c:'ꉓ',d:'ꁕ',e:'ꏂ',f:'ꊰ',g:'ꍌ',h:'ꂾ',i:'ꀤ',j:'ꀭ',k:'ꀘ',l:'ꒊ',m:'ꂵ',n:'ꋊ',o:'ꄲ',p:'ꉣ',r:'ꋪ',s:'ꌚ',t:'ꓔ',u:'ꐇ',v:'ꀰ',w:'ꅐ',x:'ꉧ',y:'ꌩ',z:'ꁴ'});},
  eg:function(t){return cm(t,{a:'Ä',b:'ß',c:'Ç',d:'Ð',e:'Ë',g:'Ğ',h:'Ħ',i:'Ï',j:'Ĵ',k:'Ķ',l:'Ł',n:'Ñ',o:'Ö',s:'Ş',t:'Ŧ',u:'Ü',w:'Ŵ',y:'Ÿ',z:'Ž'});},
  ar:function(t){return cm(t,{a:'ɑ',b:'ɓ',c:'ɔ',d:'ɗ',e:'є',f:'ƒ',g:'ɡ',h:'ɦ',i:'ı',j:'ʝ',k:'ƙ',l:'ʟ',m:'ɱ',n:'ɲ',o:'ơ',p:'ρ',r:'ʀ',s:'ʂ',t:'ƭ',u:'ʊ',v:'ʋ',w:'ɰ',y:'ʎ',z:'ʐ'});},
  rg:function(t){return cm(t,{a:'ꋫ',b:'ꃃ',c:'ꉔ',d:'ꂠ',e:'ꏂ',f:'ꊰ',g:'ꁅ',h:'ꁝ',i:'ꂑ',j:'ꀭ',k:'ꀗ',l:'꒒',m:'ꂵ',n:'꓅',o:'ꄲ',p:'ꉣ',q:'ꆰ',r:'ꋪ',s:'ꌦ',t:'꓄',u:'꒤',v:'ꃴ',w:'ꅐ',x:'ꉧ',y:'ꌦ',z:'ꁴ'});},
  lp:function(t){return cm(t,{a:'ꪖ',b:'ᥲ',c:'ᥴ',d:'ᦔ',e:'ꫀ',f:'ᠻ',g:'ᧁ',h:'ꫝ',i:'ɿ',j:'ᒎ',k:'ᛕ',l:'ꪶ',m:'ꪑ',n:'ꪀ',o:'ꪮ',p:'ꪜ',q:'ꪟ',r:'ɿ',s:'ᦓ',t:'ȶ',u:'ꪊ',v:'ꪜ',w:'ꪝ',x:'᥊',y:'ꪗ',z:'ɀ'});},
  lt:function(t){return cm(t,{a:'ⲁ',b:'Ⲃ',c:'ⲥ',d:'ⲇ',e:'ⲉ',f:'ⲋ',g:'ⳋ',h:'ⲏ',i:'ⲓ',j:'ϳ',k:'ⲕ',l:'ⳑ',m:'ⲙ',n:'ⲛ',o:'ⲟ',p:'ⲣ',q:'ⳋ',r:'ⲅ',s:'ⲋ',t:'τ',u:'υ',v:'ⱱ',w:'ⲱ',x:'ⲭ',y:'ⲩ',z:'ⲍ'});},
  fn:function(t){return cm(t,{a:'ą',b:'ҍ',c:'ç',d:'ɖ',e:'ⱸ',f:'⨏',g:'ɠ',h:'ɦ',i:'ɪ',j:'ʝ',k:'ⱪ',l:'ⱡ',m:'ɱ',n:'ŋ',o:'օ',p:'ⱷ',q:'ϙ',r:'ɽ',s:'ʂ',t:'ȶ',u:'᭘',v:'ⱱ',w:'ⱳ',x:'᥊',y:'ƴ',z:'ⱬ'});},
  cr:function(t){return cm(t,{a:'ᗩ',b:'ᗷ',c:'ᑕ',d:'ᗪ',e:'E',f:'ᖴ',g:'G',h:'ᕼ',i:'I',j:'ᒍ',k:'K',l:'ᒪ',m:'ᗰ',n:'ᑎ',o:'O',p:'ᑭ',q:'ᑫ',r:'ᖇ',s:'ᔕ',t:'T',u:'ᑌ',v:'ᐯ',w:'ᗯ',x:'᙭',y:'Y',z:'ᘔ'});},
  par:function(t){return cm(t,{a:'⒜',b:'⒝',c:'⒞',d:'⒟',e:'⒠',f:'⒡',g:'⒢',h:'⒣',i:'⒤',j:'⒥',k:'⒦',l:'⒧',m:'⒨',n:'⒩',o:'⒪',p:'⒫',q:'⒬',r:'⒭',s:'⒮',t:'⒯',u:'⒰',v:'⒱',w:'⒲',x:'⒳',y:'⒴',z:'⒵'});},
  sub:function(t){return cm(t,{a:'ₐ',e:'ₑ',h:'ₕ',i:'ᵢ',j:'ⱼ',k:'ₖ',l:'ₗ',m:'ₘ',n:'ₙ',o:'ₒ',p:'ₚ',r:'ᵣ',s:'ₛ',t:'ₜ',u:'ᵤ',v:'ᵥ',x:'ₓ'});},
  mir:function(t){return cm(t,{a:'ɒ',b:'d',c:'ɔ',d:'b',e:'ɘ',f:'ʇ',g:'ǫ',h:'ʜ',i:'i',j:'ꞁ',k:'ʞ',l:'l',m:'m',n:'n',o:'o',p:'q',q:'p',r:'ɿ',s:'ƨ',t:'ƚ',u:'u',v:'v',w:'w',x:'x',y:'y',z:'z'});}
};
function rev(t){return[...t].reverse().join('');}
function flip(t){return F.up(t);}
function mirror(t){return rev(F.mir(t));}

var zu=['̍','̎','̄','̅','̿','̑','̆','̐','͒','͗','͑','̇','̈','̊','͂'];
function zg(){return zu[Math.floor(Math.random()*zu.length)];}
function W(c,l,r){return c===' '?' ':l+c+r;}

function ZG(t,u,m,d,s){
  var U='̍̎̄̅̿̑̆̐͒͗͑̇̈̊͂̓̈́͊͋͌̃̂̌͐̀́̋̏̒̓̔̽̉ͣͤͥͦͧͨͩͪͫͬͭͮͯ̾͛͆̚';
  var M='̴̵̶̸̷̡̢̧̨̛̀́̕͘͜͟͢͝͞͠͡';
  var D='̖̗̘̙̜̝̞̟̠̤̥̦̩̪̫̬̭̮̯̰̱̲̳̹̺̻̼͇͈͉͍͎͓͔͕͖͙͚̣ͅ';
  var i=0;
  return[...t].map(function(c){
    if(c===' '||c==='\n')return c;
    var o=c,k;i++;
    for(k=0;k<u;k++)o+=U.charAt((i*7+k*13+s*5)%U.length);
    for(k=0;k<m;k++)o+=M.charAt((i*3+k*5+s)%M.length);
    for(k=0;k<d;k++)o+=D.charAt((i*11+k*7+s*3)%D.length);
    return o;
  }).join('');
}
var cats=[
{id:'all',lb:'All'},
{id:'stylish',lb:'Stylish',fs:[
{n:'Script Cursiva',f:function(t){return F.cu(t);}},
{n:'Script Negrita',f:function(t){return F.bs(t);}},
{n:'Cursiva',f:function(t){return F.it(t);}},
{n:'Negrita Cursiva',f:function(t){return F.bi(t);}},
{n:'Fraktur Gótica',f:function(t){return F.fr(t);}},
{n:'Inglés Antiguo Negrita',f:function(t){return F.oe(t);}},
{n:'Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Script Suave',f:function(t){return F.sm(t);}},
{n:'Cirílico Urbano',f:function(t){return F.ur(t);}},
{n:'Versalitas',f:function(t){return F.sc(t);}},
{n:'Vintage',f:function(t){return F.vt(t);}},
{n:'Aristocrático',f:function(t){return F.ar(t);}},
{n:'Áspero',f:function(t){return F.rg(t);}},
{n:'Bucle',f:function(t){return F.lp(t);}},
{n:'Delgada',f:function(t){return F.lt(t);}},
{n:'Fina',f:function(t){return F.fn(t);}},
{n:'Curva',f:function(t){return F.cr(t);}}
]},
{id:'3d',lb:'3D Fonts',fs:[
{n:'Sombra Negrita 3D',f:function(t){return[...F.bo(t)].map(function(c){return c===' '?' ':c+'̲';}).join('')+'\n'+'░'.repeat(t.length);}},
{n:'Letras Bloque 3D',f:function(t){return cm(t,{a:'🄰',b:'🄱',c:'🄲',d:'🄳',e:'🄴',f:'🄵',g:'🄶',h:'🄷',i:'🄸',j:'🄹',k:'🄺',l:'🄻',m:'🄼',n:'🄽',o:'🄾',p:'🄿',q:'🅀',r:'🅁',s:'🅂',t:'🅃',u:'🅄',v:'🅅',w:'🅆',x:'🅇',y:'🅈',z:'🅉'});}},
{n:'Apilado 3D',f:function(t){return F.bo(t)+'\n'+[...t].map(function(c){return c===' '?' ':'▀';}).join('');}},
{n:'Doble Capa 3D',f:function(t){return F.ds(t)+'̲';}},
{n:'Cubo 3D',f:function(t){return[...t].map(function(c){return W(c,'[',']');}).join('');}},
{n:'Relieve 3D',f:function(t){return[...t].map(function(c){if(c===' ')return' ';return c+'͆';}).join('');}},
{n:'Contorno 3D',f:function(t){return cm(t,{a:'𝕒',b:'𝕓',c:'𝕔',d:'𝕕',e:'𝕖',f:'𝕗',g:'𝕘',h:'𝕙',i:'𝕚',j:'𝕛',k:'𝕜',l:'𝕝',m:'𝕞',n:'𝕟',o:'𝕠',p:'𝕡',q:'𝕢',r:'𝕣',s:'𝕤',t:'𝕥',u:'𝕦',v:'𝕧',w:'𝕨',x:'𝕩',y:'𝕪',z:'𝕫'})+'̲';}},
{n:'Sombra Externa 3D',f:function(t){return F.sb(t)+'̣';}},
{n:'Bloque Pesado 3D',f:function(t){return[...t].map(function(c){return W(c,'█','█');}).join('');}},
{n:'Grabado 3D',f:function(t){return[...t].map(function(c){return W(c,'⟦','⟧');}).join('');}},
{n:'Enmarcado Negrita 3D',f:function(t){return'╔══╗\n║'+F.bo(t)+'║\n╚══╝';}},
{n:'Sombra Estrella 3D',f:function(t){return F.bo(t)+' ✦';}}
]},
{id:'neon',lb:'Neon & Glow',fs:[
{n:'Neón Morado',f:function(t){return'░▒▓ '+F.bo(t)+' ▓▒░';}},
{n:'Neón Fuego',f:function(t){return'🔥'+F.sb(t)+'🔥';}},
{n:'Neón Estrella',f:function(t){return'✨'+F.ds(t)+'✨';}},
{n:'Neón Rayo',f:function(t){return'⚡'+F.sb(t)+'⚡';}},
{n:'Neón Diamante',f:function(t){return'💎'+F.bs(t)+'💎';}},
{n:'Neón Corona',f:function(t){return'👑'+F.bo(t)+'👑';}},
{n:'Neón Cyber',f:function(t){return'【'+F.sb(t)+'】';}},
{n:'Neón Onda',f:function(t){return'〰'+F.ds(t)+'〰';}},
{n:'Neón Galaxia',f:function(t){return'🌌✨'+F.cu(t)+'✨🌌';}},
{n:'Neón Láser',f:function(t){return'▸▸▸ '+F.sb(t)+' ◂◂◂';}},
{n:'Neón Pulso',f:function(t){return'◈◈ '+F.bo(t)+' ◈◈';}},
{n:'Neón Cuchilla',f:function(t){return'⫸'+F.sb(t)+'⫷';}}
]},
{id:'cyberpunk',lb:'Cyberpunk',fs:[
{n:'Cyber Código',f:function(t){return F.mn(t)+'_';}},
{n:'Cyber Oriental',f:function(t){return F.ea(t);}},
{n:'Cyber Glitch',f:function(t){return[...t].map(function(c){return c+zg()+zg();}).join('');}},
{n:'Cyber Matriz',f:function(t){return[...F.mn(t)].map(function(c){return c+'̾';}).join('');}},
{n:'Cyber Barra',f:function(t){return[...t].map(function(c){return c+'͟';}).join('');}},
{n:'Cyber Bloque',f:function(t){return'▐'+F.sb(t)+'▌';}},
{n:'Cyber Raya',f:function(t){return'╠══╡'+F.mn(t)+'╞══╣';}},
{n:'Cyber Flecha',f:function(t){return'⟹ '+F.sb(t)+' ⟸';}},
{n:'Cyber Etiqueta',f:function(t){return'<'+F.mn(t)+'>';}},
{n:'Cyber Neón',f:function(t){return'⬡'+F.ea(t)+'⬡';}},
{n:'Cyber Escaneo',f:function(t){return[...F.ss(t)].map(function(c){return c+'̈';}).join('');}},
{n:'Cyber Enchufe',f:function(t){return'⚙ '+F.mn(t)+' ⚙';}}
]},
{id:'trendy',lb:'Trending',fs:[
{n:'Estética Y2K',f:function(t){return'✦ '+F.wi(t)+' ✦';}},
{n:'Retro Años 80',f:function(t){return'▓▓ '+F.sb(t)+' ▓▓';}},
{n:'Onda TikTok',f:function(t){return'🎵✨ '+F.bs(t)+' ✨🎵';}},
{n:'Estética Instagram',f:function(t){return'🌸 '+F.cu(t)+' 🌸';}},
{n:'Marca de Lujo',f:function(t){return'👑 '+F.bo(t)+' 👑';}},
{n:'Soft Girl',f:function(t){return'🌷🦋 '+F.bs(t)+' 🦋🌷';}},
{n:'Dark Academia',f:function(t){return'📚✒ '+F.fr(t)+' ✒📚';}},
{n:'Cottagecore',f:function(t){return'🍄🌿 '+F.sm(t)+' 🌿🍄';}},
{n:'E-Girl',f:function(t){return'🖤⛓ '+F.bi(t)+' ⛓🖤';}},
{n:'Baddie',f:function(t){return'💅🔥 '+F.sb(t)+' 🔥💅';}},
{n:'Streetwear',f:function(t){return'🧢👟 '+F.ea(t)+' 👟🧢';}},
{n:'Estilo K-Pop',f:function(t){return'✨💜 '+F.bs(t)+' 💜✨';}}
]},
{id:'fancy',lb:'Fancy',fs:[
{n:'Negrita',f:function(t){return F.bo(t);}},
{n:'Sans Negrita',f:function(t){return F.sb(t);}},
{n:'Sans Negrita Cursiva',f:function(t){return F.sbi(t);}},
{n:'Sans Serif',f:function(t){return F.ss(t);}},
{n:'Monospace',f:function(t){return F.mn(t);}},
{n:'Ancho Completo',f:function(t){return F.wi(t);}},
{n:'Superíndice Pequeño',f:function(t){return F.tn(t);}},
{n:'Subíndice',f:function(t){return F.sub(t);}},
{n:'Entre Paréntesis',f:function(t){return F.par(t);}},
{n:'Medieval',f:function(t){return F.md(t);}},
{n:'Metal Edgy',f:function(t){return F.eg(t);}},
{n:'Al Revés',f:function(t){return F.up(t);}},
{n:'Volteado Invertido',f:function(t){return flip(t);}},
{n:'Texto Espejo',f:function(t){return mirror(t);}},
{n:'Invertido',f:function(t){return rev(t);}},
{n:'Estilo Oriental',f:function(t){return F.ea(t);}}
]},
{id:'cool',lb:'Cool',fs:[
{n:'Texto Burbuja',f:function(t){return F.bu(t);}},
{n:'Burbuja Negra',f:function(t){return F.bb(t);}},
{n:'Texto Cuadrado',f:function(t){return F.sq(t);}},
{n:'Cuadrado Oscuro',f:function(t){return F.dq(t);}},
{n:'Glitch Zalgo',f:function(t){return[...t].map(function(c){return c+zg();}).join('');}},
{n:'Urbano Oscuro',f:function(t){return F.ur(t);}},
{n:'Suave Cool',f:function(t){return F.sm(t);}},
{n:'Vintage Cool',f:function(t){return F.vt(t);}},
{n:'Texto Ancho',f:function(t){return F.wi(t);}},
{n:'Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Fraktur Cool',f:function(t){return F.fr(t);}},
{n:'Versalitas',f:function(t){return F.sc(t);}},
{n:'Curva',f:function(t){return F.cr(t);}}
]},
{id:'decorated',lb:'Decorated',fs:[
{n:'Borde Estrella',f:function(t){return'⊱⋆⊳ '+t+' ⊲⋆⊰';}},
{n:'Borde Corona',f:function(t){return'꧁◊✸ '+t+' ✸◊꧂';}},
{n:'Borde Flor',f:function(t){return'⊱❀⊰ '+t+' ⊱❀⊰';}},
{n:'Luz de Luna',f:function(t){return'✦⁺₊✩☽⋆ '+t+' ⋆☾✩⁺₊✦';}},
{n:'Línea Destello',f:function(t){return'⋆·˚˚°✦ '+t+' ✦°˚˚·⋆';}},
{n:'Artesanía Negrita',f:function(t){return'┗━━━━⊱ '+F.bi(t)+' ⊰━━━━┛';}},
{n:'Script Elegante',f:function(t){return'꧁✬◦°⋆ '+F.cu(t)+' ⋆°◦✬꧂';}},
{n:'Estrellas Nocturnas',f:function(t){return'★.¸¸.★ '+t+' ★.¸¸.★';}},
{n:'Estilo Cita',f:function(t){return'❝ '+t+' ❞';}},
{n:'Barra Fitness',f:function(t){return'❚█══ '+t+' ══█❚';}},
{n:'Línea Brillante',f:function(t){return'╰┈☆ '+t+' ☆┈╯';}},
{n:'Borde Simple',f:function(t){return'╭─❖ '+t+' ❖─╮';}}
]},
{id:'line',lb:'Line Fonts',fs:[
{n:'Subrayado',f:function(t){return[...t].map(function(c){return c+'̲';}).join('');}},
{n:'Tachado',f:function(t){return[...t].map(function(c){return c+'̶';}).join('');}},
{n:'Doble Subrayado',f:function(t){return[...t].map(function(c){return c+'̳';}).join('');}},
{n:'Sobrelineado',f:function(t){return[...t].map(function(c){return c+'̄';}).join('');}},
{n:'Texto Rayado',f:function(t){return[...t].map(function(c){return c+'̷';}).join('');}},
{n:'Script Corona',f:function(t){return[...t].map(function(c){return c+'͛';}).join('');}},
{n:'Punto Encima',f:function(t){return[...t].map(function(c){return c+'̇';}).join('');}},
{n:'Tilde Encima',f:function(t){return[...t].map(function(c){return c+'̴';}).join('');}},
{n:'Doble Sobrelínea',f:function(t){return[...t].map(function(c){return c+'̿';}).join('');}},
{n:'Subrayado Ondulado',f:function(t){return[...t].map(function(c){return c+'͜͡';}).join('');}},
{n:'Líneas Arriba-Abajo',f:function(t){return[...t].map(function(c){return c+'̲̅';}).join('');}},
{n:'Trazos Negrita',f:function(t){return[...t].map(function(c){return c+'͟';}).join('');}},
{n:'Breve Debajo',f:function(t){return[...t].map(function(c){return c+'̮';}).join('');}},
{n:'Tilde Vertical',f:function(t){return[...t].map(function(c){return c+'̾';}).join('');}}
]},
{id:'wrapped',lb:'Wrapped',fs:[
{n:'Envoltura Pétalo',f:function(t){return[...t].map(function(c){return W(c,'⊰','⊱');}).join('');}},
{n:'Letra Enmarcada',f:function(t){return[...t].map(function(c){return W(c,'【','】');}).join('');}},
{n:'Envoltura Media Luna',f:function(t){return[...t].map(function(c){return W(c,'☾','☽');}).join('');}},
{n:'Doble Ángulo',f:function(t){return[...t].map(function(c){return W(c,'⟪','⟫');}).join('');}},
{n:'Paréntesis Fluido',f:function(t){return[...t].map(function(c){return W(c,'❰','❱');}).join('');}},
{n:'Esquina Suave',f:function(t){return[...t].map(function(c){return W(c,'『','』');}).join('');}},
{n:'Script Flecha',f:function(t){return[...t].map(function(c){return W(c,'➹','➷');}).join('');}},
{n:'Borde Matemático',f:function(t){return[...t].map(function(c){return W(c,'⌠','⌡');}).join('');}},
{n:'Bordes Finos',f:function(t){return[...t].map(function(c){return W(c,'⦑','⦒');}).join('');}},
{n:'Curva Suave',f:function(t){return[...t].map(function(c){return W(c,'╰','╯');}).join('');}},
{n:'Paréntesis Triple',f:function(t){return[...t].map(function(c){return W(c,'⫷','⫸');}).join('');}},
{n:'Recuadro Pesado',f:function(t){return[...t].map(function(c){return W(c,'╔','╗');}).join('');}},
{n:'Recuadro Media Luna',f:function(t){return[...t].map(function(c){return W(c,'(͝','͝)');}).join('');}},
{n:'Paréntesis U',f:function(t){return[...t].map(function(c){return W(c,'⊂','⊃');}).join('');}},
{n:'Envoltura Arco',f:function(t){return[...t].map(function(c){return W(c,'╭','╮');}).join('');}}
]},
{id:'elegant',lb:'Elegant',fs:[
{n:'Destello Brillante',f:function(t){return'✧˚·̩̩̥͙˚̩̥̩̥·̩̩̥͙✧ '+t+' ✧˚·̩̩̥͙˚̩̥̩̥·̩̩̥͙✧';}},
{n:'Línea Bloque',f:function(t){return'▂▃▅▇█▓▒ '+t+' ▒▓█▇▅▃▂';}},
{n:'Borde Flor',f:function(t){return'˜°•✿•°˜ '+t+' ˜°•✿•°˜';}},
{n:'Estrellas Elegantes',f:function(t){return'✦•·.·¯˚·.·• '+t+' •·.·˚¯·.·•✦';}},
{n:'Estrellas Nocturnas',f:function(t){return'★.¸¸.•`•.¸¸.★ '+t+' ★.¸¸.•`•.¸¸.★';}},
{n:'Borde Luz de Luna',f:function(t){return'✦⁺₊✩☽⋆ '+t+' ⋆☾✩⁺₊✦';}},
{n:'Líneas Fluidas',f:function(t){return'✧•〰〰〰•★ '+t+' ✧•〰〰〰•★';}},
{n:'Encanto Floral',f:function(t){return'∴.·:¨⋆¨:·. ⚘ '+t+' ⚘ .·:¨⋆¨:·.∴';}},
{n:'Borde Perla',f:function(t){return'·:*¨༺ '+t+' ༻¨*:·';}},
{n:'Cursiva Estrellada',f:function(t){return'✦•·.·¯˚·.·• '+F.bi(t)+' •·.·˚¯·.·•✦';}},
{n:'Cursiva Luz de Luna',f:function(t){return'✦⁺₊✩☽⋆ '+F.cu(t)+' ⋆☾✩⁺₊✦';}},
{n:'Estrellas Góticas',f:function(t){return'★·.·⍣·.·★ '+F.fr(t)+' ★·.·⍣·.·★';}}
]},
{id:'instagram',lb:'Instagram',fs:[
{n:'IG Bio Cursiva',f:function(t){return F.cu(t);}},
{n:'IG Bio Negrita',f:function(t){return F.sb(t);}},
{n:'IG Estético',f:function(t){return'✨ '+F.cu(t)+' ✨';}},
{n:'IG Encabezado Story',f:function(t){return'⋆˚｡⋆ '+F.bu(t)+' ⋆｡˚⋆';}},
{n:'IG Gótica',f:function(t){return F.fr(t);}},
{n:'IG Luz de Luna',f:function(t){return'🌙 '+F.cu(t)+' 🌙';}},
{n:'IG Flor',f:function(t){return'🌸 '+F.sm(t)+' 🌸';}},
{n:'IG Elegante',f:function(t){return'꧁✬ '+F.bs(t)+' ✬꧂';}},
{n:'IG Script Negrita',f:function(t){return F.bs(t);}},
{n:'IG Doble Trazo',f:function(t){return F.ds(t);}},
{n:'IG Leyenda Estrella',f:function(t){return'⭐ '+F.bo(t)+' ⭐';}},
{n:'IG Caligrafía',f:function(t){return'⊱❀⊰ '+F.bs(t)+' ⊱❀⊰';}}
]},
{id:'twitter',lb:'Twitter',fs:[
{n:'Twitter Negrita',f:function(t){return F.bo(t);}},
{n:'Twitter Cursiva',f:function(t){return F.it(t);}},
{n:'Twitter Negrita Cursiva',f:function(t){return F.bi(t);}},
{n:'Twitter Sans Negrita',f:function(t){return F.sb(t);}},
{n:'Twitter Cursiva Script',f:function(t){return F.cu(t);}},
{n:'Twitter Mono',f:function(t){return F.mn(t);}},
{n:'Twitter Gótica',f:function(t){return F.fr(t);}},
{n:'Twitter Inglés Antiguo',f:function(t){return F.oe(t);}},
{n:'Twitter Versalitas',f:function(t){return F.sc(t);}},
{n:'Twitter Ancho',f:function(t){return F.wi(t);}},
{n:'Twitter Burbuja',f:function(t){return F.bu(t);}},
{n:'Twitter Doble Trazo',f:function(t){return F.ds(t);}}
]},
{id:'facebook',lb:'Facebook',fs:[
{n:'Facebook Negrita',f:function(t){return F.bo(t);}},
{n:'Facebook Cursiva',f:function(t){return F.cu(t);}},
{n:'Facebook Gótica',f:function(t){return F.fr(t);}},
{n:'Facebook Inglés Antiguo',f:function(t){return F.oe(t);}},
{n:'Facebook Itálica',f:function(t){return F.it(t);}},
{n:'Facebook Burbuja',f:function(t){return F.bu(t);}},
{n:'Facebook Versalitas',f:function(t){return F.sc(t);}},
{n:'Facebook Ancho',f:function(t){return F.wi(t);}},
{n:'Facebook Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Facebook Script Negrita',f:function(t){return F.bs(t);}},
{n:'Facebook Caligrafía',f:function(t){return'✦ '+F.cu(t)+' ✦';}},
{n:'Facebook Decorado',f:function(t){return'【'+F.bo(t)+'】';}}
]},
{id:'discord',lb:'Discord',fs:[
{n:'Discord Gótica',f:function(t){return F.fr(t);}},
{n:'Discord Inglés Antiguo',f:function(t){return F.oe(t);}},
{n:'Discord Negrita',f:function(t){return F.sb(t);}},
{n:'Discord Glitch',f:function(t){return[...t].map(function(c){return c+zg();}).join('');}},
{n:'Discord Cuadrado',f:function(t){return F.dq(t);}},
{n:'Discord Burbuja',f:function(t){return F.bb(t);}},
{n:'Discord Oriental',f:function(t){return F.ea(t);}},
{n:'Discord Metal',f:function(t){return F.eg(t);}},
{n:'Discord Negrita Cursiva',f:function(t){return F.sbi(t);}},
{n:'Discord Mono',f:function(t){return F.mn(t);}},
{n:'Discord Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Discord Urbano',f:function(t){return F.ur(t);}}
]},
{id:'gothic',lb:'Gothic',fs:[
{n:'Fraktur Gótica',f:function(t){return F.fr(t);}},
{n:'Inglés Antiguo Negrita',f:function(t){return F.oe(t);}},
{n:'Medieval',f:function(t){return F.md(t);}},
{n:'Gótica Oriental',f:function(t){return F.ea(t);}},
{n:'Luz de Luna Gótica',f:function(t){return'☽ '+F.fr(t)+' ☾';}},
{n:'Estrellas Góticas',f:function(t){return'⋆✩⋆ '+F.oe(t)+' ⋆✩⋆';}},
{n:'Gótica Negrita',f:function(t){return'【'+F.oe(t)+'】';}},
{n:'Gótica Edgy',f:function(t){return F.eg(t);}},
{n:'Gótica Decorada',f:function(t){return'★·.★ '+F.fr(t)+' ★·.★';}},
{n:'Urbano Oscuro',f:function(t){return F.ur(t);}},
{n:'Gótica Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Gótica Glitch',f:function(t){return[...F.fr(t)].map(function(c){return c+zg();}).join('');}}
]},
{id:'cursive',lb:'Cursive',fs:[
{n:'Script Cursiva',f:function(t){return F.cu(t);}},
{n:'Script Negrita',f:function(t){return F.bs(t);}},
{n:'Cursiva',f:function(t){return F.it(t);}},
{n:'Negrita Cursiva',f:function(t){return F.bi(t);}},
{n:'Cursiva Suave',f:function(t){return F.sm(t);}},
{n:'Aristocrático',f:function(t){return F.ar(t);}},
{n:'Cursiva Medieval',f:function(t){return F.md(t);}},
{n:'Cursiva Vintage',f:function(t){return F.vt(t);}},
{n:'Cursiva Decorada',f:function(t){return'✨ '+F.cu(t)+' ✨';}},
{n:'Cursiva Luz de Luna',f:function(t){return'✦⁺₊✩☽⋆ '+F.cu(t)+' ⋆☾✩⁺₊✦';}},
{n:'Caligrafía Elegante',f:function(t){return'꧁✬◦°⋆ '+F.bs(t)+' ⋆°◦✬꧂';}},
{n:'Script Estrellas Nocturnas',f:function(t){return'★.¸¸.★ '+F.fr(t)+' ★.¸¸.★';}},
{n:'Script Bucle',f:function(t){return F.lp(t);}}
]},
{id:'tattoo',lb:'Tattoo',fs:[
{n:'Tatuaje Gótica',f:function(t){return F.fr(t);}},
{n:'Tatuaje Inglés Antiguo',f:function(t){return F.oe(t);}},
{n:'Tatuaje Negrita',f:function(t){return F.bo(t);}},
{n:'Tatuaje Cursiva',f:function(t){return F.bs(t);}},
{n:'Tatuaje Oriental',f:function(t){return F.ea(t);}},
{n:'Tatuaje Metal',f:function(t){return F.eg(t);}},
{n:'Tatuaje Itálica',f:function(t){return F.it(t);}},
{n:'Tatuaje Versalitas',f:function(t){return F.sc(t);}},
{n:'Tatuaje Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Tatuaje Negrita Cursiva',f:function(t){return F.bi(t);}},
{n:'Tatuaje Urbano',f:function(t){return F.ur(t);}},
{n:'Tatuaje Vintage',f:function(t){return F.vt(t);}}
]},
{id:'numbers',lb:'Numbers',fs:[
{n:'Números Negrita',f:function(t){return cm(t,{'0':'𝟎','1':'𝟏','2':'𝟐','3':'𝟑','4':'𝟒','5':'𝟓','6':'𝟔','7':'𝟕','8':'𝟖','9':'𝟗'});}},
{n:'Doble Trazo',f:function(t){return cm(t,{'0':'𝟘','1':'𝟙','2':'𝟚','3':'𝟛','4':'𝟜','5':'𝟝','6':'𝟞','7':'𝟟','8':'𝟠','9':'𝟡'});}},
{n:'Números Círculo',f:function(t){return cm(t,{'0':'⓪','1':'①','2':'②','3':'③','4':'④','5':'⑤','6':'⑥','7':'⑦','8':'⑧','9':'⑨'});}},
{n:'Círculo Negro',f:function(t){return cm(t,{'0':'⓿','1':'❶','2':'❷','3':'❸','4':'❹','5':'❺','6':'❻','7':'❼','8':'❽','9':'❾'});}},
{n:'Superíndice',f:function(t){return cm(t,{'0':'⁰','1':'¹','2':'²','3':'³','4':'⁴','5':'⁵','6':'⁶','7':'⁷','8':'⁸','9':'⁹'});}},
{n:'Subíndice',f:function(t){return cm(t,{'0':'₀','1':'₁','2':'₂','3':'₃','4':'₄','5':'₅','6':'₆','7':'₇','8':'₈','9':'₉'});}},
{n:'Entre Paréntesis',f:function(t){return cm(t,{'1':'⑴','2':'⑵','3':'⑶','4':'⑷','5':'⑸','6':'⑹','7':'⑺','8':'⑻','9':'⑼','0':'⑽'});}},
{n:'Números Romanos',f:function(t){return cm(t,{'1':'Ⅰ','2':'Ⅱ','3':'Ⅲ','4':'Ⅳ','5':'Ⅴ','6':'Ⅵ','7':'Ⅶ','8':'Ⅷ','9':'Ⅸ','0':'Ⅹ'});}},
{n:'Elegante Negrita',f:function(t){return cm(t,{'0':'𝟬','1':'𝟭','2':'𝟮','3':'𝟯','4':'𝟰','5':'𝟱','6':'𝟲','7':'𝟳','8':'𝟴','9':'𝟵'});}},
{n:'Números Mono',f:function(t){return cm(t,{'0':'𝟶','1':'𝟷','2':'𝟸','3':'𝟹','4':'𝟺','5':'𝟻','6':'𝟼','7':'𝟽','8':'𝟾','9':'𝟿'});}},
{n:'Números Estrella',f:function(t){return[...t].map(function(c){return'0123456789'.indexOf(c)>=0?'✶'+c+'✶':c;}).join('');}},
{n:'Números Enmarcados',f:function(t){return[...t].map(function(c){return'0123456789'.indexOf(c)>=0?'【'+c+'】':c;}).join('');}}
]},
{id:'emoji',lb:'Emoji Fonts',fs:[
{n:'Alfabeto Emoji',f:function(t){return cm(t,{a:'🅐',b:'🅑',c:'🅒',d:'🅓',e:'🅔',f:'🅕',g:'🅖',h:'🅗',i:'🅘',j:'🅙',k:'🅚',l:'🅛',m:'🅜',n:'🅝',o:'🅞',p:'🅟',q:'🅠',r:'🅡',s:'🅢',t:'🅣',u:'🅤',v:'🅥',w:'🅦',x:'🅧',y:'🅨',z:'🅩'});}},
{n:'Alfabeto Bandera',f:function(t){return cm(t,{a:'🇦',b:'🇧',c:'🇨',d:'🇩',e:'🇪',f:'🇫',g:'🇬',h:'🇭',i:'🇮',j:'🇯',k:'🇰',l:'🇱',m:'🇲',n:'🇳',o:'🇴',p:'🇵',q:'🇶',r:'🇷',s:'🇸',t:'🇹',u:'🇺',v:'🇻',w:'🇼',x:'🇽',y:'🇾',z:'🇿'});}},
{n:'Estilo Corazón ❤️',f:function(t){return'❤️ '+t+' ❤️';}},
{n:'Estilo Fuego 🔥',f:function(t){return'🔥 '+t+' 🔥';}},
{n:'Arcoíris 🌈',f:function(t){return'🌈 '+t+' 🌈';}},
{n:'Estilo Corona 👑',f:function(t){return'👑 '+t+' 👑';}},
{n:'Diamante 💎',f:function(t){return'💎 '+t+' 💎';}},
{n:'Flor 🌸',f:function(t){return'🌸🌺 '+t+' 🌺🌸';}},
{n:'Rayo ⚡',f:function(t){return'⚡ '+t+' ⚡';}},
{n:'Galaxia 🌌',f:function(t){return'🌌✨ '+t+' ✨🌌';}},
{n:'Mariposa 🦋',f:function(t){return'🦋✨ '+t+' ✨🦋';}},
{n:'Música 🎵',f:function(t){return'🎵🎶 '+t+' 🎶🎵';}},
{n:'Gaming 🎮',f:function(t){return'🎮⚡ '+t+' ⚡🎮';}},
{n:'Noche de Luna 🌙',f:function(t){return'🌙⭐ '+t+' ⭐🌙';}},
{n:'Oro de Lujo ✨',f:function(t){return'✨👑💎 '+t+' 💎👑✨';}}
]},
{id:'roblox',lb:'Roblox',fs:[
{n:'Roblox Negrita',f:function(t){return F.bo(t);}},
{n:'Roblox Gótica',f:function(t){return F.oe(t);}},
{n:'Roblox Oriental',f:function(t){return F.ea(t);}},
{n:'Roblox Burbuja',f:function(t){return F.bu(t);}},
{n:'Roblox Cuadrado Oscuro',f:function(t){return F.dq(t);}},
{n:'Roblox Cursiva',f:function(t){return F.cu(t);}},
{n:'Roblox Fraktur',f:function(t){return F.fr(t);}},
{n:'Roblox Doble Trazo',f:function(t){return F.ds(t);}},
{n:'Roblox Vintage',f:function(t){return F.vt(t);}},
{n:'Roblox Glitch',f:function(t){return[...t].map(function(c){return c+zg();}).join('');}},
{n:'Roblox Versalitas',f:function(t){return F.sc(t);}},
{n:'Roblox Decorado',f:function(t){return'【'+F.oe(t)+'】';}}
]},
{id:'mixed',lb:'Mixed',fs:[
{n:'Mix 1',f:function(t){return[...t].map(function(c,i){var fs=[F.sm,F.fr,F.vt,F.bo,F.cu];return fs[i%5](c);}).join('');}},
{n:'Mix 2',f:function(t){return[...t].map(function(c,i){var fs=[F.ur,F.it,F.oe,F.bu,F.mn];return fs[i%5](c);}).join('');}},
{n:'Mix 3',f:function(t){return[...t].map(function(c,i){return i%2===0?F.bi(c):F.fr(c);}).join('');}},
{n:'Mix 4',f:function(t){return'⋆✩⋆ '+[...t].map(function(c,i){return i%2===0?F.bs(c):F.ds(c);}).join('')+' ⋆✩⋆';}},
{n:'Mix 5',f:function(t){return[...t].map(function(c,i){return i%2===0?F.cu(c):F.sb(c);}).join('');}},
{n:'Mix 6',f:function(t){return[...t].map(function(c,i){return i%2===0?F.bs(c):F.ur(c);}).join('');}},
{n:'Mix 7',f:function(t){return[...t].map(function(c,i){return i%2===0?F.fr(c):F.sm(c);}).join('');}},
{n:'Mix 8',f:function(t){return[...t].map(function(c,i){return i%2===0?F.oe(c):F.bu(c);}).join('');}},
{n:'Mix 9',f:function(t){return[...t].map(function(c,i){return i%2===0?F.dq(c):F.mn(c);}).join('');}},
{n:'Mix 10',f:function(t){return[...t].map(function(c,i){return i%3===0?F.cu(c):i%3===1?F.bo(c):F.fr(c);}).join('');}},
{n:'Mix 11',f:function(t){return'✦▄✦ '+[...t].map(function(c,i){return i%2===0?F.bb(c):F.mn(c);}).join('')+' ✦▄✦';}},
{n:'Mix 12',f:function(t){return[...t].map(function(c,i){return i%3===0?F.vt(c):i%3===1?F.it(c):F.bu(c);}).join('');}}
]},
{id:'cute',lb:'Lindas',fs:[
{n:'Dark Bubble',f:function(t){return F.bb(t);}},
{n:'Cute Bubble',f:function(t){return '♡ '+F.bu(t)+' ♡';}},
{n:'Cursive Cute',f:function(t){return F.cu(t);}},
{n:'Bold Script',f:function(t){return F.bs(t);}},
{n:'Tiny Font',f:function(t){return F.tn(t);}},
{n:'Double Struck',f:function(t){return F.ds(t);}},
{n:'Kawaii Smile',f:function(t){return '(◕‿◕) '+F.sc(t);}},
{n:'Soft Ribbon',f:function(t){return '꒰ '+F.sc(t)+' ꒱ ♡';}},
{n:'Bear Hug',f:function(t){return 'ʕ•ᴥ•ʔ '+F.cu(t);}},
{n:'Bunny Love',f:function(t){return '૮₍ ˶ᵔ ᵕ ᵔ˶ ₎ა '+F.it(t);}},
{n:'Kitty Face',f:function(t){return '(=^･ω･^=) '+F.sc(t);}},
{n:'Shooting Star',f:function(t){return '☆彡 '+F.it(t)+' ☆';}},
{n:'Flower Girl',f:function(t){return '❀ '+F.bi(t)+' ❀';}},
{n:'Fairy Dust',f:function(t){return '⋆˚｡⋆୨୧˚ '+F.cu(t)+' ˚୨୧⋆｡˚⋆';}},
{n:'Candy Pop',f:function(t){return '🍭 '+F.bu(t)+' 🍬';}},
{n:'Heart Steps',f:function(t){return [...t].map(function(c,i){return c===' '?' ':c+(i%2?'♥':'♡');}).join('');}}
]},
{id:'bold',lb:'Negrita',fs:[
{n:'Bold Serif',f:function(t){return F.bo(t);}},
{n:'Bold Sans',f:function(t){return F.sb(t);}},
{n:'Bold Italic',f:function(t){return F.bi(t);}},
{n:'Bold Sans Italic',f:function(t){return F.sbi(t);}},
{n:'Bold Script',f:function(t){return F.bs(t);}},
{n:'Bold Gothic',f:function(t){return F.oe(t);}},
{n:'Bold Squares',f:function(t){return F.dq(t);}},
{n:'Bold Bubbles',f:function(t){return F.bb(t);}},
{n:'Bold Underline',f:function(t){return [...(F.sb(t))].map(function(c){return c===' '?c:c+'̲';}).join('');}},
{n:'Bold Spaced',f:function(t){return (F.sb(t)).split(' ').map(function(w){return [...w].join(' ');}).join(' \u2003 ');}},
{n:'Bold Name',f:function(t){return '꧁༺ '+F.bo(t)+' ༻꧂';}},
{n:'Bold Stars',f:function(t){return '★ '+F.sb(t)+' ★';}},
{n:'Bold Crown',f:function(t){return '♛ '+F.bs(t)+' ♛';}},
{n:'Bold Brackets',f:function(t){return '【'+F.sb(t)+'】';}},
{n:'Bold Fire',f:function(t){return '🔥 '+F.bi(t)+' 🔥';}},
{n:'Bold Arrow',f:function(t){return '➤ '+F.sbi(t);}}
]},
{id:'italic',lb:'Itálica',fs:[
{n:'Italic Serif',f:function(t){return F.it(t);}},
{n:'Italic Sans',f:function(t){return cv(t,'𝘢𝘣𝘤𝘥𝘦𝘧𝘨𝘩𝘪𝘫𝘬𝘭𝘮𝘯𝘰𝘱𝘲𝘳𝘴𝘵𝘶𝘷𝘸𝘹𝘺𝘻','𝘈𝘉𝘊𝘋𝘌𝘍𝘎𝘏𝘐𝘑𝘒𝘓𝘔𝘕𝘖𝘗𝘘𝘙𝘚𝘛𝘜𝘝𝘞𝘟𝘠𝘡');}},
{n:'Bold Italic',f:function(t){return F.bi(t);}},
{n:'Bold Sans Italic',f:function(t){return F.sbi(t);}},
{n:'Italic Script',f:function(t){return F.cu(t);}},
{n:'Bold Italic Script',f:function(t){return F.bs(t);}},
{n:'Italic Underline',f:function(t){return [...(F.it(t))].map(function(c){return c===' '?c:c+'̲';}).join('');}},
{n:'Italic Strike',f:function(t){return [...(cv(t,'𝘢𝘣𝘤𝘥𝘦𝘧𝘨𝘩𝘪𝘫𝘬𝘭𝘮𝘯𝘰𝘱𝘲𝘳𝘴𝘵𝘶𝘷𝘸𝘹𝘺𝘻','𝘈𝘉𝘊𝘋𝘌𝘍𝘎𝘏𝘐𝘑𝘒𝘓𝘔𝘕𝘖𝘗𝘘𝘙𝘚𝘛𝘜𝘝𝘞𝘟𝘠𝘡'))].map(function(c){return c===' '?c:c+'̶';}).join('');}},
{n:'Italic Spaced',f:function(t){return (cv(t,'𝘢𝘣𝘤𝘥𝘦𝘧𝘨𝘩𝘪𝘫𝘬𝘭𝘮𝘯𝘰𝘱𝘲𝘳𝘴𝘵𝘶𝘷𝘸𝘹𝘺𝘻','𝘈𝘉𝘊𝘋𝘌𝘍𝘎𝘏𝘐𝘑𝘒𝘓𝘔𝘕𝘖𝘗𝘘𝘙𝘚𝘛𝘜𝘝𝘞𝘟𝘠𝘡')).split(' ').map(function(w){return [...w].join(' ');}).join(' \u2003 ');}},
{n:'Italic Quote',f:function(t){return '“'+F.it(t)+'”';}},
{n:'Italic Stars',f:function(t){return '✧ '+F.bi(t)+' ✧';}},
{n:'Italic Hearts',f:function(t){return '♡ '+cv(t,'𝘢𝘣𝘤𝘥𝘦𝘧𝘨𝘩𝘪𝘫𝘬𝘭𝘮𝘯𝘰𝘱𝘲𝘳𝘴𝘵𝘶𝘷𝘸𝘹𝘺𝘻','𝘈𝘉𝘊𝘋𝘌𝘍𝘎𝘏𝘐𝘑𝘒𝘓𝘔𝘕𝘖𝘗𝘘𝘙𝘚𝘛𝘜𝘝𝘞𝘟𝘠𝘡')+' ♡';}},
{n:'Italic Name',f:function(t){return '꧁ '+F.bi(t)+' ꧂';}},
{n:'Italic Brackets',f:function(t){return '『'+F.sbi(t)+'』';}},
{n:'Italic Wave',f:function(t){return '〰 '+F.it(t)+' 〰';}},
{n:'Italic Arrow',f:function(t){return '➳ '+F.cu(t);}}
]},
{id:'small',lb:'Pequeñas',fs:[
{n:'Small Caps',f:function(t){return F.sc(t);}},
{n:'Small Caps Lower',f:function(t){return F.sc(t.toLowerCase());}},
{n:'Small Caps Spaced',f:function(t){return (F.sc(t)).split(' ').map(function(w){return [...w].join(' ');}).join(' \u2003 ');}},
{n:'Small Caps Underline',f:function(t){return [...(F.sc(t))].map(function(c){return c===' '?c:c+'̲';}).join('');}},
{n:'Small Caps Strike',f:function(t){return [...(F.sc(t))].map(function(c){return c===' '?c:c+'̶';}).join('');}},
{n:'Small Caps Dots',f:function(t){return [...(F.sc(t))].filter(function(c){return c!==' ';}).join('·');}},
{n:'Small Caps Stars',f:function(t){return '⋆ '+F.sc(t)+' ⋆';}},
{n:'Small Caps Hearts',f:function(t){return '♡ '+F.sc(t)+' ♡';}},
{n:'Small Caps Brackets',f:function(t){return '【'+F.sc(t)+'】';}},
{n:'Small Caps Wave',f:function(t){return '〰 '+F.sc(t)+' 〰';}},
{n:'Small Caps Name',f:function(t){return '꧁ '+F.sc(t)+' ꧂';}},
{n:'Small Sans',f:function(t){return F.ss(t);}},
{n:'Small Mono',f:function(t){return F.mn(t);}},
{n:'Small Bubbles',f:function(t){return F.bu(t);}},
{n:'Small Parentheses',f:function(t){return F.par(t);}},
{n:'Small Superscript',f:function(t){return F.tn(t);}}
]},
{id:'tiny',lb:'Diminutas',fs:[
{n:'Tiny Superscript',f:function(t){return F.tn(t);}},
{n:'Tiny Subscript',f:function(t){return F.sub(t);}},
{n:'Tiny Wave',f:function(t){return [...t].map(function(c,i){return i%2?F.sub(c):F.tn(c);}).join('');}},
{n:'Tiny Spaced',f:function(t){return (F.tn(t)).split(' ').map(function(w){return [...w].join(' ');}).join(' \u2003 ');}},
{n:'Tiny Dots',f:function(t){return [...(F.tn(t))].filter(function(c){return c!==' ';}).join('·');}},
{n:'Tiny Reverse',f:function(t){return [...F.tn(t)].reverse().join('');}},
{n:'Tiny Stars',f:function(t){return '⋆｡˚ '+F.tn(t)+' ˚｡⋆';}},
{n:'Tiny Hearts',f:function(t){return '♡ '+F.tn(t)+' ♡';}},
{n:'Tiny Brackets',f:function(t){return '⁽'+F.tn(t)+'⁾';}},
{n:'Tiny Sparkle',f:function(t){return '✧ '+F.tn(t)+' ✧';}},
{n:'Tiny Cloud',f:function(t){return '☁ '+F.tn(t)+' ☁';}},
{n:'Tiny Moon',f:function(t){return '☾ '+F.sub(t)+' ☽';}},
{n:'Tiny Flower',f:function(t){return '❀ '+F.tn(t)+' ❀';}},
{n:'Tiny Bow',f:function(t){return '୨୧ '+F.tn(t)+' ୨୧';}},
{n:'Tiny Music',f:function(t){return '♪ '+F.tn(t)+' ♫';}},
{n:'Tiny Mix',f:function(t){return [...t].map(function(c,i){return i%2?F.tn(c):F.sc(c);}).join('');}}
]},
{id:'glitch',lb:'Glitch',fs:[
{n:'Light Glitch',f:function(t){return ZG(t,1,0,1,1);}},
{n:'Medium Glitch',f:function(t){return ZG(t,2,1,2,2);}},
{n:'Heavy Glitch',f:function(t){return ZG(t,5,1,5,3);}},
{n:'Cursed Zalgo',f:function(t){return ZG(t,9,2,9,4);}},
{n:'Glitch Up',f:function(t){return ZG(t,4,0,0,5);}},
{n:'Glitch Down',f:function(t){return ZG(t,0,0,4,6);}},
{n:'Glitch Strike',f:function(t){return ZG(t,1,1,1,7);}},
{n:'Glitch Caps',f:function(t){return ZG(t.toUpperCase(),3,0,3,8);}},
{n:'Glitch Crown',f:function(t){return ZG(t,6,0,1,9);}},
{n:'Glitch Drip',f:function(t){return ZG(t,1,0,7,10);}},
{n:'Glitch Noise',f:function(t){return ZG(t,3,2,3,11);}},
{n:'Glitch Blocks',f:function(t){return '▓▒░ '+ZG(t,1,0,1,12)+' ░▒▓';}},
{n:'Error Glitch',f:function(t){return '⚠ '+ZG(t.toUpperCase(),1,0,1,13)+' ⚠';}},
{n:'Spaced Glitch',f:function(t){return ZG([...t].join(' '),2,0,2,14);}},
{n:'Upside Glitch',f:function(t){return ZG(F.up(t),2,0,2,15);}},
{n:'Mirror Glitch',f:function(t){return ZG([...t].reverse().join(''),2,0,2,16);}}
]},
{id:'pubg',lb:'PUBG',fs:[
{n:'Royal Legend',f:function(t){return '꧁༒☬ '+F.bs(t)+' ☬༒꧂';}},
{n:'Killer Tag',f:function(t){return '×͜× '+F.sc(t);}},
{n:'Pro Player',f:function(t){return 'ᴾᴿᴼ '+F.sb(t);}},
{n:'Clan 么',f:function(t){return '么 '+F.oe(t);}},
{n:'Warrior 亗',f:function(t){return '亗 '+F.sc(t)+' 亗';}},
{n:'Star Rush',f:function(t){return '★彡 '+F.bi(t)+' 彡★';}},
{n:'Squad Box',f:function(t){return '『'+F.wi(t)+'』';}},
{n:'Sword Master',f:function(t){return '⚔ '+F.fr(t)+' ⚔';}},
{n:'Skull Sniper',f:function(t){return '☠ '+F.mn(t)+' ☠';}},
{n:'Sniper 乂',f:function(t){return '乂 '+F.sb(t)+' 乂';}},
{n:'Ghost',f:function(t){return 'ʚ '+F.sc(t)+' ɞ';}},
{n:'King Crown',f:function(t){return '♛ '+F.bo(t)+' ♛';}},
{n:'Fire Boss',f:function(t){return '🔥 '+F.sbi(t)+' 🔥';}},
{n:'Chicken Dinner',f:function(t){return '🐔 '+F.ds(t)+' 🍗';}},
{n:'Elite Brackets',f:function(t){return '【 '+F.sc(t)+' 】';}},
{n:'Gothic Boss',f:function(t){return F.oe(t);}},
{n:'Dragon',f:function(t){return '༺ '+F.fr(t)+' ༻';}},
{n:'Thunder',f:function(t){return 'ϟ '+F.sb(t)+' ϟ';}}
]}
];

// ----- runtime: wire up PRE-RENDERED cards (no rebuild) -----
function tabClick(id){switchTab(id);}

function bindTabs(){
  // Tabs are <a href> links to separate pages; nothing to bind.
}

function updateAll(){
  var t=T();
  cats.filter(function(c){return c.id!=='all'&&c.fs;}).forEach(function(cat){
    cat.fs.forEach(function(font,idx){
      var el=G('p-'+cat.id+'-'+idx);
      if(el){
        var raw=font.f(t);
        el.textContent=raw;
        var card=el.closest('.card');
        if(card)card.dataset.raw=raw;
      }
    });
  });
  renderFavs();
}

function switchTab(id){
  document.querySelectorAll('.tab').forEach(function(b){b.classList.toggle('on',b.dataset.id===id);});
  document.querySelectorAll('.cs').forEach(function(s){s.style.display=(id==='all'||s.dataset.cat===id)?'':'none';});
  G('srch').value='';
  document.querySelectorAll('.card').forEach(function(c){c.style.display='';});
}

function doSearch(){
  var q=G('srch').value.toLowerCase().trim();
  var vis=0;
  document.querySelectorAll('.card').forEach(function(card){
    var match=!q||card.dataset.nm&&card.dataset.nm.indexOf(q)>=0;
    card.style.display=match?'':'none';
    if(match)vis++;
  });
  document.querySelectorAll('.cs').forEach(function(sec){
    var hv=[].slice.call(sec.querySelectorAll('.card')).some(function(c){return c.style.display!=='none';});
    sec.style.display=hv?'':'none';
  });
  G('st').textContent=q;
  G('nr').classList.toggle('on',vis===0&&!!q);
}

function toggleFav(id,btn){
  var idx=favs.indexOf(id);
  if(idx>=0)favs.splice(idx,1);else favs.push(id);
  saveFavs();
  document.querySelectorAll('#secs .card').forEach(function(card){
    if(card.dataset.id===id){
      var fb=card.querySelector('.hb');
      if(fb){fb.textContent=favs.indexOf(id)>=0?'♥':'♡';fb.classList.toggle('on',favs.indexOf(id)>=0);}
    }
  });
  renderFavs();
}

function renderFavs(){
  var grid=G('favGrid'),empty=G('favEmpty'),badge=G('fcount'),t=T();
  grid.innerHTML='';badge.textContent=favs.length;
  if(!favs.length){empty.style.display='';return;}
  empty.style.display='none';
  favs.forEach(function(id){
    var parts=id.split('-');
    var idx=parseInt(parts[parts.length-1]);
    var catId=parts.slice(0,-1).join('-');
    var cat=cats.filter(function(c){return c.id===catId;})[0];
    if(!cat||!cat.fs||!cat.fs[idx])return;
    var font=cat.fs[idx];
    var raw=font.f(t);
    var card=document.createElement('div');
    card.className='card';card.dataset.id=id;card.dataset.raw=raw;
    card.innerHTML='<div class="ct"><span class="fn">⭐ '+font.n+'</span><div class="ca"><button class="hb on" onclick="toggleFav(\''+id+'\',this)">♥</button><button class="cb" onclick="copyEl(this)">Copiar</button></div></div><div class="pv" style="font-size:'+sz+'px">'+raw+'</div>';
    grid.appendChild(card);
  });
}

function doCopy(text,btn){
  if(navigator.clipboard && navigator.clipboard.writeText){
    navigator.clipboard.writeText(text).then(function(){
      btn.textContent='✓ ¡Copiado!';btn.classList.add('ok');
      setTimeout(function(){btn.textContent='Copiar';btn.classList.remove('ok');},1800);
      showToast();
    }).catch(function(){fallbackCopy(text,btn);});
  } else {
    fallbackCopy(text,btn);
  }
}
function fallbackCopy(text,btn){
  var ta=document.createElement('textarea');
  ta.value=text;ta.style.fontSize='12pt';ta.style.position='fixed';ta.style.top='0';ta.style.left='0';ta.style.opacity='0';
  ta.setAttribute('readonly','');
  document.body.appendChild(ta);ta.focus();ta.select();ta.setSelectionRange(0,99999);
  try{document.execCommand('copy');btn.textContent='✓ ¡Copiado!';btn.classList.add('ok');
    setTimeout(function(){btn.textContent='Copiar';btn.classList.remove('ok');},1800);showToast();}catch(e){}
  document.body.removeChild(ta);
}
function copyFont(btn,id){
  var card=btn.closest('.card');
  var raw=card&&card.dataset.raw;
  if(!raw){var el=G('p-'+id)||btn.closest('.card').querySelector('.pv');if(!el)return;raw=el.innerText||el.textContent;}
  doCopy(raw,btn);
}
function copyEl(btn){
  var card=btn.closest('.card');
  var raw=card&&card.dataset.raw;
  if(!raw){var el=card.querySelector('.pv');if(!el)return;raw=el.innerText||el.textContent;}
  doCopy(raw,btn);
}
function showToast(){var t=G('tst');t.classList.add('on');setTimeout(function(){t.classList.remove('on');},2200);}
function setSize(val){sz=parseInt(val);G('szv').textContent=val+'px';document.querySelectorAll('.pv').forEach(function(el){el.style.fontSize=val+'px';});}

function markFavs(){
  document.querySelectorAll('#secs .card').forEach(function(card){
    var on=favs.indexOf(card.dataset.id)>=0,fb=card.querySelector('.hb');
    if(fb){fb.textContent=on?'♥':'♡';fb.classList.toggle('on',on);}
  });
}

function showActiveTab(){
  var o=G('tabOuter'),a=o&&o.querySelector('.tab.on');
  if(o&&a&&a.dataset.id!=='all'){var x=a.getBoundingClientRect().left-o.getBoundingClientRect().left+o.scrollLeft;o.scrollLeft=Math.max(0,x-(o.clientWidth-a.offsetWidth)/2);}
}

bindTabs();
markFavs();
showActiveTab();
updateAll();

G('inp').addEventListener('input',function(){
  G('cc').textContent=this.value.length+'/200';
  if(tmr)clearTimeout(tmr);
  tmr=setTimeout(updateAll,200);
});
G('srch').addEventListener('input',doSearch);
G('szr').addEventListener('input',function(){setSize(this.value);});
window.toggleFav=toggleFav;window.copyFont=copyFont;window.copyEl=copyEl;
})();