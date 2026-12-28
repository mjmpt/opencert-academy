import { at, group, repeat, front, line, path, box, dot, tick, label } from './art.mjs'
import { chassis } from './devices.mjs'
import { pane } from './panels.mjs'

export const lens=at(0,0,1,line('M19 19l43 49','INK',19)+line('M19 19l43 49','url(#gold)',14)+
  line('M21 19 43 45','INK',19)+line('M21 19 43 45','url(#steel)',14)+
  dot(-5,-5,46,'#7fdafe60','INK',3)+dot(-5,-5,41,'none','url(#steel)',7)+
  dot(-5,-5,37,'none','INK',2)+line('M-32-14q6-15 21-18','white',5))
export const magnifier=front(0,0,lens)
export const key=front(0,0,
  path('M-20 1H70V23H59V35H46V23H34V39H22V23H-20Z','#dd781c')+
  path('M-20-10H70V12H59V24H46V12H34V28H22V12H-20Z','url(#gold)')+
  line('M-15-3H63','white',3)+dot(-41,6,36,'#de7f20','INK')+dot(-41,-4,36,'url(#gold)','INK')+
  dot(-52,-4,10,'white','INK',2.4)+line('M-22-17q9 12 0 26','#de7f20',3))
export const person=dot(0,-10,13,'MID','INK')+path('M-23 21a23 17 0 0 1 46 0Z','MAIN')
export const idcard=pane(180,110,'white',
  path('M0 21V7q0-7 7-7h166q7 0 7 7v14Z','MAIN')+
  line('M12 11h35m103 0h15','white',4)+box(12,32,59,63,4,'PALE')+at(41,64,1,person)+
  line('M85 40h76m-76 14h53m-53 14h64','MAIN',4)+line('M85 83h45','INK',8,' stroke-dasharray="1 5"'))
export const phone=pane(81,145,'INK',box(5,5,71,134,6,'url(#sky)','none')+
  line('M29 10h23M33 133h17','INK',3)+dot(40,47,19,'MAIN','none')+tick(40,48,.85)+
  label(11,94,16,'072614','INK')+line('M18 106h46','MID',3))
export const passkey=front(0,0,
  box(26,-15,57,31,3,'url(#silver)')+box(59,-8,9,5,0,'INK','none')+box(59,5,9,5,0,'INK','none')+
  box(-73,-24,119,57,21,'MID')+box(-73,-30,119,57,21,'url(#glass)')+
  dot(-51,-2,8,'PALE','INK')+dot(12,-2,17,'url(#gold)','white',1.8)+dot(12,-2,8,'none','INK'))
export const vault=chassis(130,58,136,box(7,7,116,122,6,'url(#edge)')+
  box(15,15,100,106,4,'url(#sky)')+dot(65,68,33,'#193550','INK')+
  dot(65,68,27,'none','white',4)+repeat(6,i=>group('transform="rotate('+60*i+' 65 68)"',
    line('M65 68v24','SOFT',5)+dot(65,96,3,'white')))+dot(65,68,11,'url(#gold)','INK')+
  repeat(2,i=>box(4,22+i*73,12,20,2,'url(#steel)')),box(7,7,116,44,0,'none','SOFT',2),
  box(5,7,48,122,1,'none','MAIN',1.5)+line('M15 18v66m5-66v66','SOFT',2))
export const list=repeat(3,i=>at(0,i*27,1,
  box(0,0,17,17,3,'PALE','MAIN',2)+(i<2?tick(9,8,.52,'MAIN'):'')+
  line('M28 5h51m-51 9h31','INK',3)))
export const clipboard=pane(112,139,'url(#edge)',box(7,7,98,125,4,'white')+
  at(16,38,1,list)+box(27,-5,58,21,4,'url(#silver)')+line('M48 4h16','INK',3))
export const paper=pane(104,127,'white',line('M15 19h40','MAIN',6)+
  line('M15 38h74M15 50h62M15 62h72M15 74h41','INK',3.5)+box(15,92,34,17,2,'SOFT','MAIN',1.2)+
  line('M60 108l7-13 9 9 10-6','MAIN',2.5))
export const books=repeat(3,i=>at(i%2?-6:4,26-i*26,1,chassis(123,83,24,
  box(2,3,118,18,1,'white','INK',1.5)+line('M7 9h51m-40 5h89','SOFT',1.7),
  box(5,5,113,73,2,'none','SOFT',1.7)+line('M18 60h82m-82-9h49','white',3),
  line('M13 5v14m6-14v14m51-14v14','white',2),i%2?['INK','MAIN','INK']:['MAIN','INK','MAIN'])))+
  path('M60 12l18-5 19 9-7 1-2 6Z','url(#gold)')
export const folder=front(-77,-40,
  path('M0 98V-12Q0-18 6-18H55L70-3H144Q153-3 153 5V98Z','#ea9223')+
  box(8,2,136,90,4,'white')+line('M18 12h42','SOFT',3)+
  path('M0 98 21 24Q22 18 28 18H164Q175 18 171 27L153 98Z','url(#gold)')+
  line('M26 27H158','white',2.2)+box(41,44,59,26,2,'white')+line('M49 53h42m-42 9h21','INK',2))
export const calendar=pane(130,110,'white',path('M0 29V6Q0 0 6 0H124Q130 0 130 6V29Z','MAIN')+
  line('M24-6v17m82-17v17','INK',7)+repeat(15,i=>box(12+(i%5)*22,39+Math.floor(i/5)*22,15,14,2,i===8?'#ffa72f':i<7?'MID':'SOFT','none')))
export const gear=front(0,0,repeat(8,i=>group('transform="rotate('+i*45+')"',
  box(-11,-60,22,28,2,'MAIN')))+dot(0,0,47,'url(#edge)','INK',2.3)+dot(0,0,31,'MAIN','INK',2)+dot(0,0,21,'#fff','INK',2))
export const wrench=front(0,0,path('M-52 28 5-28Q4-64 42-64L22-42 29-26 46-22 66-44Q71-6 28-5L-29 54C-49 74-73 48-52 28Z','url(#steel)')+
  dot(-41,42,7,'white','INK')+line('M-28 27 11-13','INK',5))
