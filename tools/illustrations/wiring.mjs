import { at, line, box, label, shade } from './art.mjs'
import { ap, antenna, portsBox, gateway, cable, plug, jack, cordEnd } from './devices.mjs'
import { monitor, browser, alarm } from './panels.mjs'

// A physical cable terminates at a specific socket. Diagram links instead
// join the symbols behind their silhouettes, with no free-floating ends.
const amber='#ff9e25'
const uplink=jack(172,93,1.14,5), downlink=jack(172,139,1.14,4)
export const trunk=
  shade('M31 134 231 75 330 139 121 213Z')+
  at(172,139,1.14,portsBox())+at(172,93,1.14,portsBox())+
  cable('M'+cordEnd(uplink)+'C396 159 358 221 '+cordEnd(downlink),amber,12)+
  plug(uplink)+plug(downlink)

const port=jack(273,87,.9,2)
export const wireless=
  shade('M34 157 265 87 365 139 114 218Z')+
  at(273,87,.9,portsBox())+
  cable('M'+cordEnd(port)+'C339 178 261 225 145 179',amber,10)+plug(port)+
  at(96,165,.87,ap)+at(96,145,.88,antenna)

export const core=
  shade('M23 168 203 103 378 168 201 219Z')+
  line('M110 66H290M110 66V171M290 66V171','INK',6)+
  line('M110 66H290M110 66V171M290 66V171','MID',2.4)+
  line('M110 66 290 171M290 66 209 113M191 124 110 171','MID',4,' stroke-dasharray="7 7"')+
  at(110,64,.85,gateway)+at(290,64,.85,gateway)+
  at(110,171,.68,portsBox())+at(290,171,.68,portsBox())

const request=label(9,24,17,'GET /devices','#ffbf4a')+
  label(9,49,16,'200 OK','#61edc8')+label(9,75,15,'[{"id":42}]','#b3dcff')
export const automation=
  at(148,109,1.03,browser(request))+
  at(279,163,.81,portsBox())

const events=line('M8 11h20m10 0h62M8 31h20m10 0h42M8 72h20m10 0h47','#92cafa',5)+
  line('M8 51h20m10 0h63','#ffb644',5)+at(130,39,.63,alarm)
export const operations=
  at(153,115,.94,monitor(events))+
  at(284,155,.78,portsBox())

export const wifiEdge=
  at(287,102,1.1,gateway)+
  cable('M149 177C235 234 358 211 300 147',amber,10)+
  box(280,126,22,18,4,'#102e46','INK',1.6)+
  line('M291 135l10 13','INK',13)+line('M291 135l10 13',amber,9)+
  at(108,150,.9,ap)+at(108,133,.99,antenna)
