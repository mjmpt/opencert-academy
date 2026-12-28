import { at, repeat, front, line, path, box, dot, tick, label } from './art.mjs'
import { chassis } from './devices.mjs'

// Screen content occupies 160 × 90 before projection. All type is code,
// notation or short technical terms that work across interface languages.
const white='white',yellow='#ffbd48',mint='#55e1bd',pale='#9fcfff'
export const pane=(w,h,fill,body,r=7)=>front(-w/2,-h/2+w*.15,
  box(-7,-4,w,h,r,'url(#edge)')+box(0,0,w,h,r,fill)+body)
export const badge=(txt,size=28,color='url(#enamel)',f=white)=>pane(Math.round(txt.length*size*.61)+32,57,color,label(15,28+size*.33,size,txt,f))
export const browser=(body,white=false)=>pane(180,120,'url(#sky)',
  box(6,21,168,93,3,white?'white':'url(#glass)','INK',1.5)+
  dot(12,11,3,'#ff9348')+dot(22,11,3,'MID')+dot(32,11,3,'MAIN')+
  line('M46 11h56m56 0h9','MID',2.8)+at(10,23,1,body))
export function monitor(body) {
  return at(0,77,1,chassis(56,44,6,'','','',['url(#sky)','MID','SOFT']))+
    front(-12,39,box(-8,-5,30,39,1,'MID')+box(0,-1,30,39,1,'url(#silver)'))+
    at(0,-21,1,pane(184,115,'INK',
      box(6,6,172,95,2,'url(#glass)','MID',1.2)+line('M85 108h14','SOFT',2.5)+at(12,9,1,body)))
}
export function laptop(body) {
  return at(-42,-39,.91,pane(186,113,'INK',box(6,6,174,101,2,'url(#glass)','MID',1.5)+at(13,11,1,body))+
    at(45,76,1,chassis(186,90,8,line('M73 4h40','INK',2)+dot(175,4,1.8,'#00a887'),
      box(62,5,62,24,2,'PALE','MID',1.5)+box(12,33,162,50,3,'INK')+
      repeat(5,i=>line('M18 '+(40+i*9)+'h151','SOFT',4,' stroke-dasharray="6 6"'))+line('M62 40h48','white',4),
      line('M10 4h17m6 0h4','INK',2),['url(#sky)','MID','SOFT'])))
}
export const code=line('M8 12h24m-12 22h23m-35 22h18m41-11h29m-36 23h21',yellow,4)+
  line('M42 12h52M18 23h31m3 11h28m-46 22h39M20 68h32m-44 12h37m39-35h21','white',4)+
  line('M60 23h44m-79 22h31m33-11h30M91 68h33m-69 12h22',pale,4)+line('M136 6v77','MID',1.6)
export const terminal=(cmd,out='')=>label(8,24,18,'$ '+cmd,yellow)+label(8,48,16,out,mint)+
  line('M8 65h56m7 0h26M8 77h28m10 0h15',pale,3.8)
export const activity=line('M8 12h142M8 33h142M8 54h142M8 75h142M10 5v76m34-76v76m34-76v76m34-76v76m35-76v76','#4d719a',1.3)+
  line('M8 61l18-15 17 10 17-28 15 26 26-35 17 24 29-20','#63dfef',4)+dot(101,19,6,yellow,'INK')
export const performance=line('M9 10V79H151M9 57h141M9 34h141M9 11h141','#749abf',1.5)+
  line('M12 14Q29 68 142 69',yellow,4)+line('M12 65Q39 20 85 23T145 14',mint,4)+
  dot(85,23,5,'white')+line('M30 7v73m40-73v73m40-73v73','#ffffff60',1.3,' stroke-dasharray="4 5"')
export const values=repeat(8,i=>box(13+i*17,78-[29,42,38,48,39,64,59,68][i],10,[29,42,38,48,39,64,59,68][i],2,[pale,mint,yellow][i%3],'none'))+
  line('M8 80h145','white',2)
export const tracesChart=repeat(6,i=>line('M'+[6,20,20,54,67,81][i]+' '+(10+14*i)+'h'+[143,107,30,93,44,58][i],[yellow,pale,mint][i%3],6))+
  line('M10 11v28h7m14 4v9h16m12 4v10h4','white',1.4)
export const alarm=path('M0-36 40 33H-40Z','url(#gold)')+line('M0-14V6','INK',6)+dot(0,19,3.6,'INK')
export const radar=repeat(4,i=>dot(70,45,11+i*10,'none','#639fcd',1.4))+
  line('M25 45h90M70 1v88','MID',1.4)+path('M70 45L53 8Q79-5 104 22Z','#4cdabc83','none')+
  line('M70 45l34-23',mint,3)+dot(82,24,5,yellow)+dot(46,57,4,mint)+
  line('M122 30h25m-25 12h14m-14 12h21m-21 12h10','white',3)
export const topology=line('M80 22v20M24 64V42h112v22M80 42v22','white',3)+
  [[80,18],[24,67],[80,67],[136,67]].map(([x,y],i)=>box(x-15,y-11,30,22,3,i==0?yellow:'MID','white',1.6)+line('M'+(x-8)+' '+y+'h16','INK',2.5)).join('')
export const releases=(f=mint)=>line('M19 18h66q12 0 12 12v23q0 12 13 12h30M19 18v35q0 12 12 12h77','white',3)+
  [[19,18],[63,18],[52,65],[97,42],[140,65]].map(([x,y],i)=>dot(x,y,13,i===2?yellow:f,'INK')+tick(x,y,.49,'INK')).join('')
export const branches=line('M18 18H139M19 18c23 0 12 50 42 50h27c32 0 19-50 51-50','white',4)+
  [[19,18],[83,18],[139,18],[58,68],[91,68]].map(([x,y],i)=>dot(x,y,10,i<3?mint:yellow,'INK')).join('')
export const net=repeat(2,i=>repeat(3,j=>repeat(4,k=>line('M'+(i?138:21)+' '+(17+j*28)+'L80 '+(8+k*25),'#80bded',1.75))))+
  repeat(3,i=>dot(21,17+i*28,7,mint)+dot(138,17+i*28,7,yellow))+repeat(4,i=>dot(80,8+i*25,7,'white'))
export const dialog=path('M10 8h92q7 0 7 7v17q0 7-7 7H36L20 50V39H10Q4 39 4 33V14Q4 8 10 8','white','none')+
  line('M18 19h68m-68 9h43','MAIN',3.3)+path('M68 47h78q7 0 7 7v17q0 6-7 6H132v10l-18-10H68q-7 0-7-7V54q0-7 7-7',mint,'none')+
  line('M74 58h64m-64 9h35','INK',3.3)
export const layout=box(6,6,148,19,2,'MAIN','none')+box(6,32,49,51,2,'MID','none')+
  line('M64 37h78M64 47h53m-53 11h64','INK',3)+box(64,68,31,13,2,'MAIN','none')+dot(29,55,12,'white')
export const dbtable=box(2,2,156,22,2,'MAIN','none')+line('M12 13h20m32 0h28m27 0h19','white',3)+
  line('M48 2v84M108 2v84M2 42h155M2 64h155','MID',1.7)+
  repeat(3,i=>line('M16 '+(33+21*i)+'h16m30 0h'+(32-i*6)+'M120 '+(33+21*i)+'h22','INK',3))
export const editor=(symbol,fill='MAIN')=>pane(116,76,fill,line('M0 16h116','INK',1.6)+
  line('M10 8h1m8 0h1m8 0h1','white',3.6)+label(58-symbol.length*10.4,58,34,symbol,'white'))
export const grid=pane(163,94,'white',at(2,1,1,dbtable))
export const report=box(8,6,144,14,2,'SOFT','none')+line('M15 13h32','MAIN',3)+
  dot(40,54,23,'none','SOFT',9)+line('M40 31a23 23 0 1 1-23 23','MAIN',9)+
  [16,28,21,39,49].map((h,i)=>box(80+i*15,77-h,10,h,2,i===3?yellow:'MAIN','none')).join('')
export const roadmap=repeat(4,i=>line('M6 '+(12+i*21)+'h146','SOFT',1.3)+
  box([13,58,44,110][i],4+i*21,[48,41,66,34][i],15,3,['MAIN','MID',yellow,'MAIN'][i],'INK',1.4))
export const backlog=repeat(3,i=>at(4+52*i,2,1,
  box(0,0,46,87,3,'PALE','SOFT',1.3)+line('M8 10h29','MAIN',4)+
  repeat([3,1,2][i],j=>box(5,20+j*22,36,16,2,[yellow,'MID','white'][(i+j)%3],'INK',1.5)+line('M11 '+(28+j*22)+'h13','INK',1.8))))
export const diff=line('M11 12h88M11 77h57','SOFT',3.8)+
  box(5,23,140,17,2,'#633747','none')+box(5,44,140,17,2,'#145551','none')+
  line('M13 31h9m11 0h71','#ff8a86',3)+line('M13 52h9m-4-4v8m15-4h97',mint,3)
