// The academy illustrations share the same perspective and materials as
// the course covers. Keep the seal and page legible at phone width.
import { at, repeat, group, front, top, line, path, box, dot, shade, tick, guides, traces } from './art.mjs'
import { chassis, portsBox, cable } from './devices.mjs'
import { books } from './props.mjs'

const ribbon=path('M-16 7L-28 54L-13 47L-5 60L4 13Z','MAIN')+
  path('M17 7L26 52L11 46L4 58L-3 9Z','MID')+
  line('M-13 29l-4 13m28-13 3 12','SOFT',2)+
  dot(0,0,27,'url(#gold)','INK',2.4)+dot(0,0,22,'none','#fff6cf',1.8)+
  dot(0,0,18,'#ffb735','#ce751f',1.3)+tick(0,1,.91,'INK')
const mark=path('M-16-11 0-3 16-11V9L0 17-16 9Z','MAIN','none')+
  path('M0-3 16-11V9L0 17Z','INK','none')+line('M0-2v18','white',2)
export const certificate=front(-88,-28,
  box(-6,-4,176,112,5,'url(#edge)')+box(0,0,176,112,5,'#fffefa')+
  box(6,6,164,100,2,'none','MID',1.7)+box(10,10,156,92,1,'none','SOFT',1.2)+
  line('M11 25V11H25m126 0h14v14M11 86v15h14','MAIN',2.5)+
  at(88,26,.76,mark)+line('M40 48h96','INK',5.5)+line('M29 61h118m-99 9h80','MID',3)+
  line('M24 91h44','INK',1.3)+line('M30 87q24-24 13-7t10 3q2 6 10 1','MAIN',2.5)+
  at(139,91,1,ribbon))

const shell=box(-7,-3,276,181,9,'url(#edge)')+
  box(0,0,276,181,9,'INK')+box(9,10,258,159,4,'url(#glass)','MID',1.6)+
  dot(138,5,1.8,'SOFT')+line('M120 175h36','MID',1.8)
const editor=path('M10 30V15Q10 11 14 11H262Q266 11 266 15V30Z','url(#sky)','none')+
  dot(20,20,3,'#ff9348')+dot(31,20,3,'MID')+dot(42,20,3,'MAIN')+
  line('M57 20h70M242 20h12','MID',3)+
  line('M29 49l13 11-13 11m23 0h17','white',5.6)+
  line('M29 92h19m43 0h23m-85 25h5m8 25h29','#ffb54b',4.4)+
  line('M58 92h23m-38 13h46m-23 12h51m-88 13h21m35 12h18','#84c7ff',4.4)+
  line('M99 105h22m-77 12h12m4 13h34m10 0h20M30 154h23','white',4.4)
const lab=path('M140 31H266V165Q266 168 262 168H140Z','url(#enamel)','none')+
  line('M140 31v137','MID',2)+
  line('M159 51h88','white',4)+
  repeat(3,i=>at(169,79+i*30,1,dot(0,0,10,i<2?'#79f8c7':'SOFT','none')+
    (i<2?tick(0,0,.49,'INK'):dot(0,0,4,'MAIN'))+
    line('M21-4h52','white',3.8)+line('M21 5h31','SOFT',2.6)))
// The screen and deck meet along one hinge. The keyboard's long axis
// follows that edge and every key sits on the same plane as the trackpad.
const keys=box(19,43,238,77,5,'#597b9f','INK',1.6)+repeat(5,i=>line('M28 '+(51+14*i)+'h217','#142e4e',10,' stroke-linecap="square" stroke-dasharray="2.5 13"'))+
  box(75,46,124,11,1.6,'INK','none')+line('M81 48h111','#698caf',1.1)
const deck=chassis(276,142,12,
  line('M5 3h264','white',1.8)+line('M110 3h56','INK',4)+dot(263,7,2.1,'#0c9570'),
  keys+box(90,5,96,31,3,'#d7e8f7','#6c93bc',1.7)+
  box(17,128,242,9,2,'INK')+line('M24 133h71m85 0h71','MID',3.5)+
  line('M8 62v44m259-44v44','MAIN',3,' stroke-dasharray="1 5"'),
  line('M20 6h13m7 0h13m9 0h8','INK',4),['url(#sky)','MID','url(#silver)'])
const terminal=group('transform="matrix(1 -.3 .16 1 137 105)"',shell+editor+lab)+at(374.96,286.1,1,deck)
const equipment=at(531,151,1,portsBox())+at(531,111,1,portsBox())+
  cable('M626 159C706 197 661 239 598 237Q551 234 463 262','#ff9e25',10.5)+
  at(614,154,1,path('M-7-3 6-7 24 2 11 6Z','white')+path('M-7-3V6L11 15V6Z','#ffba49')+
    path('M11 6 24 2v9L11 15Z','#f49521')+line('M0-2 9 2','INK',1.5))
const benchLines=group('opacity=".75"',line('M24 242l525-158M125 350l491-148M320 377l341-102M143 222 437 369M24 180l236 118M385 38l271 136','MID',1.3,' stroke-dasharray="5 7"')+
  line('M41 142l44-13 37 18 42-13M94 111l-31-16M544 75l72-22 39 19m-145 249 65-19 42 21 51-15M326 345l-74 23-38-19','MID',2)+
  [[41,142],[63,95],[655,72],[668,308],[214,349]].map(([x,y])=>dot(x,y,4.7,'white','MID',2)).join('')+
  line('M76 171h16m-8-8v16M478 38h16m-8-8v16M593 283h16m-8-8v16','MID',2))
export const studio=benchLines+shade('M51 326 166 293 514 187 638 241 309 382 239 346 131 371Z')+
  shade('M402 208 567 143 661 197 488 245Z')+equipment+terminal+
  at(126,297,.97,books)+at(101,221,.79,certificate)
export const achievement=guides+traces+shade('M50 169 196 125 345 198 220 233Z')+
  at(142,129,.98,books)+at(241,114,1.23,certificate)
