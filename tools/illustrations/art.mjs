// SVG primitives for the certification catalog. Units are in the 400 x 240
// drawing plane. Faces rise by .30 on the long axis and .50 in depth.
const palettes = {
  blue:   '142f59 195adc 589bff b5d6ff eaf3ff',
  azure:  '153758 086ab7 3da8f1 9edaff e7f6ff',
  navy:   '162e50 264e94 6598ef b4cff5 eaf2ff',
  teal:   '0b3740 00716b 25c1a8 93ecda defff6',
  ocean:  '0c344d 006787 28b6cb 97e6ee e0fbff',
  indigo: '242d60 434abf 8288fd c4caff eef0ff',
  violet: '332452 6845b3 a282ee d4bfff f6efff',
  amber:  '472c23 c1561e f5963a ffd19c fff1e0',
  gold:   '443121 aa5a18 f1a322 ffda88 fff5da',
  slate:  '142e43 2b5674 67a3c5 b2d9ed e7f5fa',
  coral:  '412744 b23b54 f87679 ffb9b0 ffede9',
}
const gradients = {
  enamel: ['MID','MAIN','INK'],
  sky: ['#fff','PALE','SOFT'],
  edge: ['SOFT','MID','MAIN'],
  gold: ['#fff4bf','#ffbf41','#f48820'],
  steel: ['#7797ac','#f3ffff','#bed9ea','#fff','#87adc4'],
  glass: ['#203f63','#152f52','#10263e'],
  silver: ['#f9fcff','#e1eef7','#aac4d7'],
}
export function svg(title, palette, content, viewport='400 240') {
  const colors = palettes[palette].split(' ')
  const tokens = ['INK','MAIN','MID','SOFT','PALE']
  const defs = Object.entries(gradients).filter(([id])=>content.includes('url(#'+id+')')).map(([id,colors])=>
    '<linearGradient id="'+id+'" x2="0.35" y2="1">'+colors.map((c,i)=>'<stop offset="'+i/(colors.length-1)+'" stop-color="'+c+'"/>').join('')+'</linearGradient>')
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${viewport}" fill="none" stroke="INK" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
<title>${title}</title>
<defs>${defs.join('\n')}</defs>
${content}
</svg>
`.replace(/INK|MAIN|MID|SOFT|PALE/g, k=>'#'+colors[tokens.indexOf(k)])
}
export const repeat=(n,fn)=>Array.from({length:n},(_,i)=>fn(i)).join('')
export const group=(attrs,obj)=>'<g '+attrs+'>'+obj+'</g>'
export const at=(x,y,s,obj)=>group(`transform="translate(${x} ${y}) scale(${s})"`,obj)
export const front=(x,y,obj)=>group(`transform="matrix(1 -.3 0 1 ${x} ${y})"`,obj)
export const top=(x,y,obj)=>group(`transform="matrix(1 -.3 -1 -.5 ${x} ${y})"`,obj)
export const side=(x,y,obj)=>group(`transform="matrix(1 .5 0 1 ${x} ${y})"`,obj)
export const line=(d,s='INK',w=2.2,attr='')=>`<path d="${d}" stroke="${s}" stroke-width="${w}"${attr}/>`
export const path=(d,f,s='INK',w=2.2)=>`<path d="${d}" fill="${f}" stroke="${s}" stroke-width="${w}"/>`
export const box=(x,y,w,h,r=0,f='white',s='INK',sw=2.2)=>`<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="${r}" fill="${f}" stroke="${s}" stroke-width="${sw}"/>`
export const dot=(x,y,r,f,s='none',w=2)=>`<circle cx="${x}" cy="${y}" r="${r}" fill="${f}" stroke="${s}" stroke-width="${w}"/>`
export const oval=(x,y,a,b,f,s='INK',w=2)=>`<ellipse cx="${x}" cy="${y}" rx="${a}" ry="${b}" fill="${f}" stroke="${s}" stroke-width="${w}"/>`
export const label=(x,y,size,txt,f='white')=>`<text x="${x}" y="${y}" font-family="monospace" font-size="${size}" font-weight="bold" fill="${f}" stroke="none">${txt.replaceAll("&","&amp;").replaceAll("<","&lt;").replaceAll(">","&gt;")}</text>`
export const shade=d=>group('opacity=".16"',path(d,'MAIN','none'))
export const tick=(x,y,s=1,c='white')=>at(x,y,s,line('M-12 0l8 8L13-10',c,5.5))
export const spark=(x,y)=>line(`M${x-4} ${y}h8m-4-4v8`,'MID',1.5)
export const guides=group('opacity=".62"',
  line('M36 138 302 58M95 191l261-78M55 84l223 112M164 39l184 92','MID',1.1,' stroke-dasharray="3 6"')+
  spark(42,102)+spark(296,32)+spark(355,172)+spark(133,207))
export const traces=group('opacity=".85"',
  line('M18 146l59-18 25 12 35-10M42 169l32-10 26 13 53-16M266 99l41-12 22 11 51-15m-75 38 29 14 29-9','MID',1.65)+
  [[18,146],[42,169],[380,83],[363,126]].map(([x,y])=>dot(x,y,3.8,'white','MID',1.7)).join(''))
// A beveled safety shield. Face centered on (0,0).
export function shield(inner=tick(0,-2,1.35),f='url(#enamel)'){
  const outline='M0-51Q18-37 45-36V-7Q45 30 0 55Q-45 30-45-7V-36Q-18-37 0-51Z'
  return front(0,0,at(-6,-4,1,path(outline,'SOFT'))+path(outline,'white')+
    at(0,0,.84,path(outline,f,'INK',1.8))+
    path('M0-39Q14-29 34-28V-5Q34 20 0 40Z','#ffffff21','none')+inner)
}
export function lock(){
  // A 110 × 98 face. Project the centers of the two sockets from
  // (20, 15) and (90, 15) on the lid, then bend a single tube between them.
  const body=path('M-29-15 76-47Q80-48 84-46L105-35Q110-33 110-26V59Q110 65 104 67L6 96Q0 98-7 95L-25 86Q-30 83-30 78V-9Q-30-13-29-15Z','url(#edge)')+
    path('M-29-15 75-46.5Q80-48 85-45.5L107-34.5Q110-33 104-31L5-1Q0 1-6-2L-27-12Q-31-14-29-15Z','url(#sky)')+
    side(-30,-15,line('M5 8v77M24 9v82','SOFT',1.8)+
      line('M9 29h11M9 35h11M9 41h11M9 47h11M9 53h11M9 59h11','MAIN',1.7))+
    front(0,0,box(0,0,110,98,8,'url(#enamel)')+box(5,5,100,88,5,'none','SOFT',1.4)+
      line('M13 9h84','MID',1.2)+
      repeat(4,i=>dot(i%2?96:14,i>1?84:14,2.4,'SOFT','INK',1.35))+
      dot(55,49,28,'INK','MID',2)+dot(55,49,23.5,'url(#silver)','white')+
      path('M50.5 49a8 8 0 1 1 9 0l3 14h-15Z','INK','INK',1.6))
  const hoop='M0 0V-39A35 35 0 0 1 70-39V0'
  const collar=(x,y)=>oval(x,y+2,14.2,6,'MAIN')+oval(x,y,14.2,6,'#efffff')+oval(x,y,11.4,4.1,'INK','none')
  const shackle=front(5,-13.5,group('stroke-linecap="butt"',
    line(hoop,'INK',22)+line(hoop,'url(#steel)',17.6)+
    line('M-5-3v-36A40 40 0 0 1 35-79M65-3v-36q0-12-7-19','white',3)+
    line('M5-5v-34a30 30 0 0 1 17-27M75-4v-35q0-17-12-29','#5f859c',2.2)))
  const rim=(x,y)=>path(`M${x-10} ${y-1}q10 6 20 0v2q-10 7-20 0Z`,'#8faebf','INK',1.25)
  return body+collar(5,-13.5)+collar(75,-34.5)+shackle+rim(5,-13.5)+rim(75,-34.5)
}
