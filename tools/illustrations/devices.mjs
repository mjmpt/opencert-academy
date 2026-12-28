import { at, repeat, group, front, top, side, line, path, box, dot, oval } from './art.mjs'

// A chassis is centered on its projected bounds. All vents, sockets and
// traces use local face coordinates so they stay aligned on smaller cards.
export function chassis(w,d,h,face='',lid='',edge='',colors=['url(#sky)','url(#edge)','PALE']){
  const x=(d-w)/2,y=+((w*.3+d*.5-h)/2).toFixed(2)
  return at(x,y,1,
    side(-d,-.5*d,box(0,0,d,h,0,colors[1])+edge)+
    top(0,0,box(0,0,w,d,0,colors[0])+lid)+
    front(0,0,box(0,0,w,h,0,colors[2])+face))
}
const vents=(x,y,n,h)=>line('M'+x+' '+y+'v'+h+'m5-'+h+'v'+h+('m5-'+h+'v'+h).repeat(n-2),'INK',1.8)
const lights=line('M0 0h5m5 0h5','#57ecba',3)+dot(23,0,2,'#ffb83d')
export function server(n=2,type='compute') {
  const panel=box(6,5,116,22,3,'url(#glass)','INK',1.5)+(
    type==='storage'?repeat(5,i=>box(10+i*20,8,16,16,1.5,'MAIN','SOFT',1.2)+line('M'+(13+i*20)+' 13h9','SOFT',2)+dot(14+i*20,20,1.5,'#67ffca'))+line('M115 11v9','white',2.8):
    type==='gpu'?repeat(3,i=>dot(23+24*i,16,8,'INK','SOFT',1.8)+dot(23+i*24,16,3,'MID'))+at(87,16,1,lights):
    line('M13 13h52M13 19h27','SOFT',2.7)+at(88,16,1,lights))+
    line('M2 3v26m124 0V3','MID',1.35)
  const unit=chassis(128,74,32,panel,box(7,6,114,62,1,'none','SOFT',1.5)+
    line('M19 48h71M19 42h71M19 36h71','MAIN',2.4,' stroke-dasharray="2 4"')+
    box(95,12,22,11,1,'MAIN','none')+line('M99 18h10','white',1.5),vents(8,8,9,16)+line('M57 9h11m-11 5h11','SOFT',2.3))
  return repeat(n,i=>at(0,(n-1-2*i)*17,1,unit))
}

const ports=repeat(6,i=>at(8+i*23,8,1,
  box(0,0,18,17,1.5,'#152c44','INK',1.3)+line('M2 3h14v9h-3v3H5v-3H2z','white',1.2)+
  line('M5 5h8','#ffb04b',2)+line('M2 21h5',i%3?'MAIN':'#13b69b',2.5)))
const unit=chassis(172,74,38,ports+line('M154 11h10m-10 6h10m-10 6h10','#05806b',3)+
  line('M5 34h161','SOFT',1.4),
  box(6,6,160,62,0,'none','SOFT',1.6)+line('M22 49h121m-121-6h121m-121-6h121','INK',2.5,' stroke-dasharray="1 4.5"')+
  box(130,12,29,12,2,'MAIN','none')+line('M136 18h10m5 0h2','white',2),
  vents(8,8,10,22)+box(59,12,8,14,1,'SOFT','none'))
export function cable(d,col='#ff922d',size=10){
  return line(d,'INK',size)+line(d,col,size-3.6)+group('transform="translate(0 -1.6)"',line(d,'#ffffff95',1.8))
}
export function portsBox(){ return unit }

// The switch sockets and plugs share a pitch and the same front projection.
// The gold boot exits along the depth axis, with the cord under its collar.
export function jack(x,y,scale,index) {
  const pos=17+23*index
  return [x+scale*(pos-49), y+scale*(25.3+16.5-.3*pos), scale]
}
export function plug([x,y,s]){
  return at(x,y,s,
    path('M-7-3 7-7 23 1 9 5Z','#ffe7a4','INK',1.8)+
    path('M-7-3V6L9 14V5Z','#ffb336','INK',1.8)+
    path('M9 5 23 1v9L9 14Z','#ec8120','INK',1.8)+
    line('M-1-2l8 4m-9 0v5m5-2v5','INK',1.4)+
    line('M16 8l6 3','INK',10)+line('M16 8l6 3','#ff9e25',6.5))
}
export const cordEnd=([x,y,s])=>[x+22*s,y+11*s].map(v=>+v.toFixed(2)).join(' ')

export const brick=chassis(43,38,43,
  line('M10 15h22m-22 8h13','white',2.8),'',line('M7 32h20','MAIN',2),['white','SOFT','MAIN'])
export const deck=chassis(145,137,20,line('M10 10h47','white',2.6)+at(106,11,1,lights),
  box(9,9,127,119,4,'none','MID',1.6),vents(12,5,9,9),['url(#sky)','MID','MAIN'])
export const chip=at(0,12,1,chassis(113,108,19,repeat(11,i=>line('M'+(6+10*i)+' 5v8l16 8','#cb751a',4)),
  box(6,6,101,96,0,'none','MID',2),repeat(10,i=>line('M'+(8+10*i)+' 5v8l-16 5','#e7941d',4)),['SOFT','MAIN','INK']))+
  at(0,-6,1,chassis(88,84,21,'',
    line('M14 42 39 15 71 27 76 58 51 72 14 42 76 58 39 15 51 72 71 27 14 42','SOFT',2.8)+
    [[14,42],[39,15],[71,27],[76,58],[51,72]].map(([x,y])=>dot(x,y,6,'white')).join('')+
    dot(47,43,9,'#ffb331','INK'),'', ['url(#enamel)','MID','MAIN']))
export function cylinder(n=3){
  return repeat(n,i=>at(0,(n-1-2*i)*16,1,
    path('M-60-16v31a60 19 0 0 0 120 0v-31','url(#edge)')+
    line('M-54-4v21m6-17v23','SOFT',2)+line('M24 7q16-2 26-9','INK',3.3)+
    dot(34,14,2.4,'white')+dot(43,11,2.4,'#ffb131')+
    oval(0,-16,60,19,'url(#sky)')+oval(0,-16,48,13,'white','MID',1.5)))
}
export const bucket=path('M-58-42l13 89c2 22 88 22 90 0l13-89Z','url(#edge)')+
  line('M-46-21l9 57','SOFT',4)+oval(0,-41,58,18,'PALE')+oval(0,-41,48,12,'MAIN')+
  line('M-50-14C-52 45 52 45 50-14','INK',4)+line('M-19 25Q0 31 19 25','INK',8)
export const container=chassis(142,78,78,box(6,5,130,68,1,'none','INK',2)+
  repeat(11,i=>line('M'+(14+11*i)+' 12v53','MID',4))+
  box(90,16,35,23,1,'white')+line('M96 22h23m-23 6h12','INK',2),
  repeat(10,i=>line('M'+(14+12*i)+' 9v60','MID',4)),
  box(5,5,68,68,1,'none','INK',2)+line('M39 6v66M8 25h63M8 54h63','MAIN',2)+
  line('M16 9v60M30 9v60M48 9v60M62 9v60','INK',2.2),['url(#sky)','MID','MAIN'])
export const tower=chassis(83,99,150,box(5,5,73,140,4,'url(#glass)')+
  box(11,11,61,17,2,'MAIN','SOFT',1.5)+line('M16 19h41','white',1.8)+
  line('M13 43h10m7 0h10','SOFT',4)+dot(63,43,6,'#49e7b6')+
  repeat(2,i=>at(41,77+i*44,1,
    dot(0,0,20,'INK','MID',2)+repeat(6,j=>group('transform="rotate('+60*j+')"',path('M2-3Q19-5 8-14Q-1-20-2-3Z','SOFT','none')))+dot(0,0,5,'MAIN','INK'))),
  vents(12,15,12,50),box(8,8,83,133,4,'none','MAIN',1.4)+vents(14,101,10,30)+dot(79,20,3,'INK'))
export const ap=oval(0,12,87,34,'url(#edge)')+path('M-87-8V12A87 34 0 0 0 87 12V-8Z','url(#edge)')+
  oval(0,-8,87,34,'url(#sky)')+oval(0,-8,66,23,'white','SOFT',2)+
  line('M-23 32q22 4 46 0','INK',7)+line('M-15 33q15 2 30 0','#53f5c2',3.5)
export const antenna=dot(0,0,7,'MAIN','white')+
  [25,44,63].map(r=>line('M-'+r+' -'+r+'q'+r+' -'+Math.round(1.05*r)+' '+r*2+' 0','MAIN',10)+
    line('M-'+r+' -'+r+'q'+r+' -'+Math.round(1.05*r)+' '+r*2+' 0','MID',4)).join('')
export const gateway=oval(0,18,74,32,'MAIN')+path('M-74-19V18A74 32 0 0 0 74 18V-19Z','url(#edge)')+
  oval(0,-19,74,32,'url(#sky)')+line('M-55-19h110m-14-7 14 7-14 7m-82 0-14-7 14-7M0-42v46m-9-7 9 7 9-7m0-31-9-8-9 8','MAIN',4)+
  at(21,29,1,lights)+line('M-51 17v11m6-9v11m6-8v11m6-9v11','INK',2)
export const wall=chassis(158,24,112,repeat(5,i=>line('M0 '+i*22.4+'h158M'+(i%2?26:53)+' '+i*22.4+'v22.4m53-22.4v22.4','INK',2))+
  path('M1 23.5h24v20H1zM54 46h51v20H54zM80 68.5h77v20H80Z','MID','none'),
  line('M53 0v24m53-24v24','INK',2),repeat(4,i=>line('M0 '+((i+1)*22.4)+'h24','INK',2)),['white','MID','url(#sky)'])
export function cloud(detail=''){
  const outline='M-53 40a31 31 0 0 1-3-62q10-38 49-36 37 2 46 37a31 31 0 1 1 6 61Z'
  return front(0,0,at(-9,-5,1,path(outline,'url(#edge)'))+
    path(outline,'url(#sky)')+line('M-45-23c13-34 60-33 73 0M-73 7q3-16 21-16M60 2q4 5 0 13','white',4)+detail)
}
export const upload=line('M-3 22v-45m-16 16 16-16 16 16','MAIN',7)
export const globe=dot(0,0,55,'url(#sky)','INK',2.4)+oval(0,0,27,55,'none','MAIN',2.4)+
  line('M-55 0H55M0-55V55M-46 29Q0 14 46 29M-46-29Q0-14 46-29','MAIN',2.4)+
  line('M-44 17Q4-62 49-9M-44 17Q-1 35 49-9','INK',2.5)+
  [[-44,17],[2,-22],[49,-9]].map(([x,y])=>dot(x,y,6,'#ffb131','INK')).join('')
