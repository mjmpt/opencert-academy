// Rebuild the static vectors from the repository root with
// node tools/illustrations/build.mjs. No generator is shipped to the browser.
import { trunk, wireless, core, operations, automation, wifiEdge } from './wiring.mjs'
import { studio, achievement } from './studio.mjs'
import { server, portsBox, brick, deck, chip, cylinder, bucket, container, tower, ap, antenna, gateway, wall, cloud, upload, globe } from './devices.mjs'
import { readFileSync, writeFileSync } from 'node:fs'
import { svg, at, group, guides, traces, shade, path, line, dot, shield, lock, front, tick, repeat, box, label } from './art.mjs'
import { pane, badge, browser, monitor, laptop, code, terminal, activity, performance, values, tracesChart, alarm, radar, topology, releases, branches, net, dialog, layout, dbtable, editor, grid, report, roadmap, backlog, diff } from './panels.mjs'
import { lens, magnifier, key, person, idcard, phone, passkey, vault, clipboard, paper, books, folder, calendar, gear, wrench } from './props.mjs'

const used = new Set()
const tints = new Map()
function draw(id,title,color,composition,base=guides+traces) {
  const key=id.startsWith('field-') ? id : 'cover-'+id
  if (used.has(key)) throw Error('Repeated illustration '+key)
  used.add(key)
  if (key.startsWith('cover-')) {
    if (!tints.has(color)) tints.set(color, [])
    tints.get(color).push('.scene-'+id)
  }
  const out=svg(title,color,base+'\n'+composition, key==='field-workbench'?'700 400':undefined)
  if (Buffer.byteLength(out)>25000) throw Error('Oversize illustration '+key)
  writeFileSync(new URL('../../app/internal/web/static/'+key+'.svg',import.meta.url),out)
}

const board=group('opacity=".86"',line('M30 133l65-19 25 13 57-17M17 160l72-22 25 13 63-19M57 173l34-10 23 12 68-20M71 193l66-20 55 27 49-15 45 22 43-13M235 75l54 27 32-10 24 12 33-10M263 124l40-12 23 12 35-11M348 148l-31-16-58 18','MID',1.9)+
  [[30,133],[17,160],[57,173],[71,193],[329,194],[378,94],[361,113],[348,148]].map(([x,y])=>dot(x,y,4,'white','MAIN',1.6)).join(''))
draw('secplus-v8','Secured connections and verified access','teal',
  shade('M107 206l130-39 62 31-122 36Z')+at(142,125,1,lock())+
  at(267,161,.86,shield(undefined,'url(#gold)')),board)
const ground=shade('M52 157 218 107 351 174 185 224Z')
// The fine outline keeps a routed link visible in either theme.
const dashed=' stroke-dasharray="6 6"'
const lead=d=>line(d,'INK',3.9,dashed)+line(d,'MID',2.2,dashed)
// Each placement gives the center, scale and object, from back to front.
const pair=(x,y,s,a,u,v,t,b)=>ground+at(x,y,s,a)+at(u,v,t,b)
const node=(x,y)=>dot(x,y,5,'#ffb63f','INK')

draw('field-security','Security controls and access checks','teal',
  ground+at(200,118,1.6,shield()),board)
draw('field-networking','Ethernet access switch with wireless access point','amber',
  pair(128,107,.84,portsBox(),299,162,.84,ap)+at(299,143,.85,antenna),guides)
draw('field-ai','Neural network processor','indigo',ground+at(202,118,1.22,chip))
draw('field-cloud','Cloud services and compute','blue',
  ground+lead('M193 100V194L117 169M193 194 258 173')+at(112,149,.61,server(2))+
  at(278,136,.655,server(3))+at(201,78,.97,cloud(upload))+node(193,194),'')

draw('ccna-v2','One Ethernet trunk between two switches','amber',trunk,guides)
draw('ccst-net','An access point wired to a switch','gold',wireless,guides)
draw('encor','Two access switches with redundant uplinks to the core','amber',core,'')
draw('az-900','Cloud compute and storage services','blue',
  ground+lead('M196 91V129H106V174M196 129H297V165')+
  at(196,74,1.02,cloud(upload))+at(106,165,.77,server(2))+at(297,161,.86,cylinder(2))+node(196,129),guides)
draw('cloudplus','Cloud workloads, storage and monitoring','ocean',
  ground+lead('M200 96V138M98 173 200 138 302 173')+
  at(200,78,1.03,cloud())+at(96,170,.8,server(2))+at(303,170,.86,cylinder(2))+
  at(200,160,.7,monitor(activity))+node(200,138),guides)
draw('az-700','Cloud gateway and network routes','azure',
  ground+lead('M95 151 204 79 302 151M95 151H302')+
  at(205,80,1.02,cloud(line('M-25-3h42m-9-9 9 9-9 9','MAIN',5)))+at(96,154,.91,gateway)+
  at(303,151,1.02,globe),guides)
draw('az-802','Server management and storage','navy',pair(147,119,.89,tower,263,164,.75,server(2,'storage')))
draw('nca-aiio','GPU servers and accelerator','violet',pair(146,107,.95,server(3,'gpu'),266,162,.73,chip))
draw('nutanix-ncp-us','File, block and object storage','ocean',pair(240,111,.92,server(3,'storage'),119,154,.8,bucket))
draw('netplus','Wireless network and edge router','amber',ground+wifiEdge,guides)
draw('hpe6-a85','Wireless campus access','azure',
  ground+lead('M79 164 200 199 321 164M200 199V124')+at(80,161,.68,ap)+at(320,161,.68,ap)+
  at(200,117,.93,ap)+at(200,99,.82,antenna)+node(200,199),'')
draw('isc2-ccsp','Protection of cloud resources','teal',pair(184,104,1.4,cloud(),288,150,1.26,shield()))
draw('juniper-jncis-sec','Gateway traffic filtering','amber',pair(227,108,1.02,wall,140,164,.98,gateway))
draw('gcp-pcse','Cloud firewall policies','ocean',pair(254,83,1.11,cloud(tick(12,-5,1.1,'MAIN')),150,146,.92,wall))
draw('aws-security-specialty','Securing object storage','teal',pair(162,104,1.35,bucket,262,142,1.3,shield()))
draw('secaiplus','Protecting machine learning infrastructure','violet',pair(179,102,1.16,chip,295,123,1.39,shield()))
draw('cks','Container security and workload isolation','teal',pair(175,114,1.11,container,273,158,1.1,shield()))
draw('securityx','Enterprise defense across network tiers','navy',
  ground+at(255,97,.85,server(3))+at(135,130,.94,wall)+at(235,162,.98,shield(undefined,'url(#gold)')))


const workstation=(body,prop,scale=.85)=>pair(155,113,.94,monitor(body),276,157,scale,prop)
const windowAnd=(body,prop,scale=.9,light=false)=>pair(164,103,1.04,browser(body,light),267,158,scale,prop)
const portable=(body,prop,scale=.89)=>pair(178,132,1.02,laptop(body),292,141,scale,prop)
const identity=(extra)=>pair(165,109,1.13,idcard,271,158,.94,extra)
const check=dot(0,0,38,'url(#enamel)','INK',2.4)+tick(0,0,1.6)
const approved=clipboard+at(53,26,.76,check)
// Topology diagrams use one junction or a direct link between each pair.
const fork=ground+lead('M200 86V136M94 174 200 136 304 174')+node(200,136)
const join=(x,y,n=3)=>repeat(n,i=>at(x+40*i,y-12*i,.83,brick))
const conversation=pane(178,105,'url(#glass)',at(9,8,1,dialog))
const mesh=at(0,28,1,deck)+line('M-80 32 0-5 80 32 0 64Z M0-5V-42','MAIN',3)+
  [[-80,32],[80,32],[0,64],[0,-30]].map(([x,y])=>at(x,y,.73,brick)).join('')

// Access, governance and security operations.
draw('sc-900','Identity verification and compliance checks','teal',identity(shield()))
draw('sc-300','Identity card and second factor','ocean',pair(152,117,1.07,idcard,276,127,1.04,phone))
draw('sc-200','Investigating a triggered detection','azure',workstation(radar,pane(111,77,'white',at(55,37,.79,alarm)),1.0))
draw('sc-100','Security architecture and trust boundaries','navy',pair(154,116,.98,wall,260,142,.84,monitor(topology)))
draw('sc-500','Securing cloud models and data','indigo',ground+
  at(176,82,1.15,cloud())+at(246,139,.93,chip)+at(111,155,.71,wall))
draw('isc2-cc','Foundations of security','teal',pair(166,135,1.15,books,271,113,1.55,shield()))
draw('isc2-cgrc','Control assessment and risk register','gold',pair(150,133,1.02,folder,249,110,1.16,approved))
draw('isc2-cissp','Enterprise security policy and oversight','navy',ground+
  at(230,110,1.16,paper)+at(160,134,1.43,shield())+at(253,172,.92,key))
draw('isc2-sscp','Administering protected infrastructure','teal',pair(160,116,.99,server(3),262,163,1.04,passkey))
draw('kca','Cluster policy checks','blue',pair(156,132,.8,mesh,277,111,1.07,clipboard))
draw('kubernetes-kcsa','Isolation of cloud native workloads','navy',pair(200,101,1.11,mesh,300,132,1.21,shield()))
draw('cilium-cca','Network policy between workloads','ocean',
  ground+lead('M66 137 165 107M237 100 333 71M237 127 324 172')+
  at(63,137,.92,brick)+at(334,72,.92,brick)+at(199,116,.765,wall)+at(334,175,.93,brick),'')
draw('cysa','Correlating suspicious activity','ocean',pair(175,122,1.02,monitor(activity),213,79,1.16,lens))
draw('cbrops','Investigating an alert in a network event log','amber',ground+operations,guides)
draw('pentestplus','Scope and assessment findings','slate',pair(164,114,1.21,clipboard,206,123,1.12,magnifier))
draw('vault-associate','A secure store for application secrets','teal',pair(171,120,1.01,vault,264,165,.97,key))
draw('vault-advanced','Replicated secret stores','slate',ground+
  at(248,94,.78,vault)+at(139,140,.86,vault)+at(269,171,.72,gear))

// Connectivity, operating systems and support.
draw('aplus','Workstation setup and hardware repair','slate',pair(143,120,.89,tower,259,135,1.21,wrench))
draw('linuxplus','System packages and shell administration','slate',portable(terminal('ls -l','/home'),gear,.96))
draw('rhcsa','Managing services on an enterprise Linux host','coral',workstation(terminal('systemctl','active'),server(2),.75))
draw('lfcs','Managing mounted file systems','azure',windowAnd(terminal('df -h','/data'),folder,.89))
draw('ccna-auto','Querying a device inventory through an API','amber',ground+automation,guides)
draw('jncia-junos','Router configuration in a terminal','navy',pair(144,96,1.22,gateway,254,123,1.03,browser(terminal('cli','> show'))))
draw('jncia-devops','Versioned network configurations','teal',portable(branches,gateway,.92))
draw('jncia-mistai','Wireless experience monitoring','ocean',pair(135,116,.95,monitor(activity),294,159,.87,ap)+at(294,137,.82,antenna),guides)
draw('jncis-ent','Enterprise routing paths','navy',
  ground+lead('M100 169 200 67 300 169Z')+
  at(200,66,.96,gateway)+at(100,169,.89,gateway)+at(300,169,.89,gateway),'')
draw('hpe3-u01','Switch installation and service','amber',pair(181,106,1.1,portsBox(),284,127,1.08,wrench))
draw('hpe6-a86','Managed switching and uplinks','ocean',
  ground+at(187,119,1.12,portsBox())+at(276,150,.84,badge('VLAN',26)))
draw('google-cloud-network-engineer','Global cloud connectivity','blue',
  ground+lead('M95 165 200 82 308 165 200 195Z')+
  at(200,75,1.1,globe)+at(90,169,.8,cloud())+at(312,169,.92,gateway)+node(200,195),'')
draw('istio-ica','Routing requests through a service mesh','indigo',
  ground+[[88,75],[200,41],[312,75],[322,157],[200,199],[78,157]].map(([x,y])=>
    line('M200 119L'+x+' '+y,'MID',3.6)+at(x,y,.75,brick)).join('')+
  at(200,119,.73,gateway),'')

// Account administration and project coordination.
draw('ab-900','Agent access and user administration','ocean',identity(conversation))
draw('sf-admin','User records and application settings','blue',windowAnd(layout,gear,1.01,true))
draw('snow-csa','Service records and table administration','teal',windowAnd(dbtable,wrench,.92,true))
draw('itil5f','Service requests and support workflow','indigo',pair(156,128,1.09,folder,253,118,1.05,
  pane(109,131,'white',at(54,48,.9,person)+line('M17 90h70m-70 14h41','MAIN',4))+at(47,24,.87,check)))
draw('pmp','Project milestones and work schedule','gold',windowAnd(roadmap,calendar,.88,true))
draw('cisa','Inspecting an audit report','gold',windowAnd(report,magnifier,1.04,true))
draw('cism','Managing the security program','navy',windowAnd(roadmap,shield(),1.15,true))
draw('crisc','Scoring risk and choosing a response','teal',windowAnd(values,shield(),1.06,true))
draw('cippe','A privacy notice, a data subject request and a protected record','indigo',windowAnd(paper,lock(),1.0,true))
draw('pspo-i','Ordering product work against the roadmap','indigo',windowAnd(backlog,pane(157,93,'url(#glass)',roadmap),.81,true))
draw('psm-i','Sprint backlog and completed work','ocean',windowAnd(backlog,approved,.81,true))
draw('pl-300','A dashboard with category and trend analysis','gold',pair(156,110,1.14,browser(report,true),270,154,.9,pane(157,93,'url(#glass)',activity)))
draw('pl-900','Connecting a low code app to a workflow','indigo',pair(223,115,1.15,browser(layout,true),124,160,.8,pane(168,97,'INK',at(4,4,1,releases()))))
const calculator=pane(108,142,'url(#edge)',box(10,11,88,31,3,'INK')+label(37,34,19,'42.00')+
  repeat(12,i=>box(10+(i%3)*31,50+Math.floor(i/3)*21,26,17,3,i==11?'#ffb537':'white','INK',1.5))+
  line('M78 119h14m-14 5h14','INK',1.8))
draw('cts4fi','Financial ledger and reconciliation','gold',pair(157,119,1.08,grid,276,125,1.03,calculator))
draw('field-business','Planning and tracking work','gold',windowAnd(roadmap,clipboard,.84,true))

// AI applications, model training and data platforms.
const prediction=front(-64,16,box(0,-29,128,58,8,'url(#glass)')+
  [19,28,12,30,39,11,30].map((h,i)=>line('M'+(15+i*11)+' '+(-h/2)+'v'+h,'#89e9f2',5)).join('')+
  line('M93 8h20m-20-8h14m-14-8h22','white',2.6))
const funnel=front(0,0,path('M-51-45H51L13 8V43L-13 57V8Z','url(#edge)')+
  line('M-37-35h74','white',3)+line('M-21-13h42','INK',2))
const labelRows=(text,color='white')=>pane(145,62,'url(#glass)',label(12,39,22,text,color))
draw('ai-901','Image, speech and neural processing','indigo',pair(166,104,1.14,chip,277,148,1.21,prediction))
draw('ai-103','Connecting an agent to a tool','blue',windowAnd(dialog,editor('{ }'),1.08)+at(185,168,.48,gear))
draw('ai-200','Deploying containerized cloud applications','azure',pair(152,115,1.12,cloud(),248,137,.93,container))
draw('ai-300','Training runs and deployment checks','violet',workstation(performance,pane(170,98,'url(#glass)',at(6,5,1,releases())),.92))
draw('aif-c01','Understanding a neural network','indigo',pair(158,125,1.05,books,251,103,1.03,pane(174,100,'url(#glass)',at(7,5,1,net))))
draw('aip-c01','Application code and conversational output','amber',portable(code,conversation,.8))
draw('nca-genl','Language models generating tokens','teal',ground+at(152,107,1.07,chip)+
  at(269,127,1.01,conversation)+at(249,175,.8,labelRows('[1,2,3]','#a8f4dc')))
draw('gcp-gail','Generative assistants for document work','indigo',pair(137,118,1.14,paper,240,133,1.09,conversation))
draw('gcp-pmle','Running model training on accelerators','violet',workstation(net,chip,.72))
draw('databricks-machine-learning-professional','Tracking model metrics across runs','indigo',pair(190,133,1.04,laptop(performance),299,138,.73,cylinder(3)))
draw('dbx-genai','Retrieving indexed documents for generation','violet',ground+at(129,122,1.13,cylinder(3))+
  at(239,92,.93,paper)+at(257,157,.91,conversation))
draw('dp-900','Relational storage and records','ocean',pair(129,115,1.22,cylinder(3),246,145,1.09,grid))
// Show the direction of data movement at each side of the transformation.
const pipelineArrow=(x,length)=>{
  const d='M'+x+' 130h'+length+'l-8-7m8 7-8 7'
  return line(d,'#ffffffaa',7)+line(d,'MAIN',4)
}
draw('dp-700','Filtering and transforming data in a pipeline','teal',
  ground+pipelineArrow(126,46)+pipelineArrow(226,43)+
  at(67,134,.83,cylinder(3))+at(200,97,1.16,funnel)+at(332,140,.615,grid),'')
const starModel=pane(144,92,'url(#glass)',
  line('M72 46L29 22M72 46L115 22M72 46L29 70M72 46L115 70','#93ecda',2.6)+
  [[29,22],[115,22],[29,70],[115,70]].map(([x,y])=>box(x-16,y-10,32,20,3,'MID','white',1.5)+line('M'+(x-9)+' '+y+'h18','INK',2.2)).join('')+
  box(50,33,44,26,3,'#ffbd48','INK',1.8)+line('M59 46h26','INK',2.8))
draw('dp-600','Lakehouse storage, semantic model and analytics report','teal',
  ground+pipelineArrow(110,20)+pipelineArrow(259,20)+
  at(64,136,.68,cylinder(3))+at(196,120,.80,starModel)+at(332,140,.62,pane(160,86,'white',report)),'')
draw('aws-data-engineer','Processing object data into a warehouse','amber',
  ground+pipelineArrow(122,18)+pipelineArrow(257,18)+
  at(67,137,.88,bucket)+at(200,103,.87,gear)+at(333,135,.81,cylinder(3)),'')
draw('google-data-practitioner','Query results and category chart','blue',pair(164,101,1.04,browser(dbtable,true),262,162,.89,pane(161,99,'url(#glass)',values)))
draw('gcp-pde','Data processing jobs and staged output','azure',ground+
  at(129,127,.97,bucket)+at(242,101,.97,browser(tracesChart))+join(224,188))
draw('gcp-pcdb','Cloud database replication','ocean',fork+at(200,75,.99,cloud())+
  at(94,157,.94,cylinder(3))+at(304,157,.94,cylinder(3)),guides)
draw('redis-associate','Key and value storage','coral',pair(169,115,1.23,cylinder(3),254,154,1.09,key))
draw('databricks-data-engineer-associate','Layered data tables and notebook queries','navy',
  ground+at(196,132,1.02,laptop(code))+repeat(3,i=>at(286+i*5,170-27*i,.63,grid)))

// Source control and software development.
const testRun=line('M33 15h81m-81 29h63m-63 29h99','white',3.6)+
  repeat(3,i=>dot(14,15+29*i,10,'#51eab4')+tick(14,15+29*i,.44,'INK'))
const prompt=label(7,24,19,'>>> 2**3','#ffbd48')+label(7,51,19,'8')+
  label(7,78,19,'>>>','#ffbd48')+line('M60 63v15','white',8)
const objectTree=pane(144,98,'white',box(46,8,52,22,4,'SOFT')+line('M72 30v17M33 65V47h78v18','INK',2.7)+
  [11,88].map(x=>box(x,64,45,24,4,'MAIN')+line('M'+(x+10)+' 76h22','white',2.4)).join(''))
const devBooks=(s)=>pair(174,121,1.18,books,288,120,1.16,editor(s))
const source=pane(148,90,'url(#glass)',at(8,5,.85,code))
const git=front(0,0,line('M-28-43V42M-28 15Q29 15 29-19V-37','MAIN',10)+
  [[-28,-43],[-28,42],[29,-37]].map(([x,y])=>dot(x,y,13,'white','INK',3)+dot(x,y,6,'#ffb333')).join(''))
draw('field-development','Editor and source code','navy',windowAnd(code,editor('</>'),1.06))
draw('pcep','First expressions in an interactive Python session','blue',pair(184,132,1.05,laptop(prompt),290,151,.94,badge('.py',32)))
draw('pcap','Python classes and inheritance','azure',workstation(code,objectTree,.94)+at(99,159,.67,badge('.py')))
draw('python-pcet','Automated test results in Python','teal',windowAnd(testRun,clipboard,.82)+at(111,171,.72,badge('.py')))
const testPyramid=front(0,0,
  path('M-64 46H64L50 18H-50Z','MAIN')+
  path('M-46 12H46L32-16H-32Z','MID')+
  path('M-28-22H28L14-50H-14Z','SOFT')+
  path('M-10-56H10L0-78Z','#ffbd48')+
  line('M-38 32h52M-26-2h34M-12-36h24','white',3.6)+
  dot(32,32,6,'#51eab4','INK',1.6)+dot(20,-2,5.5,'#51eab4','INK',1.6))
draw('istqb-ctfl','Testing pyramid, test execution checks and verification','blue',
  pair(118,142,.98,testPyramid,286,120,.92,browser(testRun)))
draw('python-pcpp1','Python modules and application composition','navy',
  ground+at(136,98,.94,source)+at(244,114,1.06,browser(layout,true))+at(143,174,.87,badge('.py',34)))
draw('cpe','Learning C++ syntax and expressions','azure',devBooks('C++'))
draw('cpa','C++ classes and object diagrams','indigo',portable(code,objectTree,.91)+at(131,168,.67,badge('C++')))
draw('jse','Browser scripting in JavaScript','gold',windowAnd(layout,editor('JS'),1,true))
draw('jsa','JavaScript program flow and tests','amber',workstation(testRun,editor('.js'),1.08))
draw('lpi-web','HTML markup and page layout','azure',pair(208,114,1.14,browser(layout,true),128,162,.96,editor('</>')))
draw('oracle-1z0-811','Java source and compilation','coral',windowAnd(code,editor('Java'),1.03))
draw('oracle-1z0-831','Running Java applications on the virtual machine','navy',pair(151,115,1.03,server(3),253,136,.99,browser(terminal('java','Main'))))
draw('oracle-1z0-1072-26','Cloud compute, virtual networking and storage architecture','coral',
  ground+lead('M196 104 128 156M196 104 268 156')+node(196,104)+
  at(196,72,.96,cloud(at(0,-2,.44,lock())))+at(124,158,.72,server(2))+at(272,158,.76,cylinder(3)),'')
draw('oracle-1z0-1085-26','Cloud regions, compute, networking and security fundamentals','coral',
  pair(166,110,1.26,cloud(),281,148,.98,shield()))
draw('github-foundations','Branching and committing source code','indigo',pair(123,127,1.14,folder,296,111,1.34,git),guides)
draw('github-admin','Organization membership and repository access','slate',identity(git))
draw('github-actions','Workflow stages and job automation','azure',windowAnd(releases(),gear,.98))
draw('github-copilot','Suggested changes in the code editor','violet',portable(diff,pane(144,90,'url(#glass)',at(3,3,.87,dialog)),.91))
draw('github-advanced-security','Scanning repositories for secrets and code vulnerabilities','teal',
  pair(160,115,1.08,browser(code),276,143,1.26,shield()))
draw('gitops-cgoa','Desired state in source control and live resources','teal',pair(144,98,1.02,browser(branches),249,146,.73,mesh))
draw('lpi-devops-200','Automated build and container packaging','slate',pair(148,109,.9,monitor(releases()),255,154,.75,container))
draw('dva-c02','Cloud development tools and code editor','amber',pair(164,110,1.27,cloud(),281,147,.95,source))
draw('dva-c03','Event driven cloud applications','amber',pair(169,129,.97,laptop(topology),273,139,.94,cloud(at(-5,-1,.49,editor('{}')))))
draw('gcp-pcd','Building and testing cloud applications','blue',pair(153,110,1.08,browser(testRun),273,152,1.13,cloud()))

// Infrastructure, observability and cloud architecture.
const blueprint=pane(199,133,'url(#glass)',repeat(8,i=>line('M'+(12+i*25)+' 9v114','#ffffff26',1))+
  repeat(5,i=>line('M9 '+(13+i*26)+'h181','#ffffff26',1))+at(19,22,1,topology))
const gauge=front(0,0,dot(0,0,58,'url(#sky)','INK')+dot(0,0,48,'url(#glass)','INK')+
  line('M-37 12A39 39 0 0 1 11-37','#5ae3ca',7)+line('M21-33A39 39 0 0 1 38 7','#ffab36',7)+
  line('M-5 5 24-22','white',4)+dot(0,0,7,'white')+line('M-14 26h28','SOFT',4))
const configuration=browser(line('M12 17h131M12 45h131M12 74h131','SOFT',4)+
  [42,98,68].map((x,i)=>dot(x,17+29*i,10,i===2?'#ffbc47':'MID','white')).join(''))
const volumes=repeat(3,i=>at(0,23-23*i,1,deck))+join(-38,6,3)
const catalog=browser(repeat(3,i=>box(5,6+i*29,21,21,3,i==1?'#ffb232':'MID')+
  line('M34 '+(11+i*29)+'h86m-86 10h52','INK',3)+tick(143,16+i*29,.51,'MAIN')),true)
const region=at(0,20,.89,deck)+at(-38,14,.62,server(2))+at(52,21,.76,cylinder(2))
draw('az-104','Managing compute resources and settings','azure',pair(152,113,1.02,server(3),267,146,.88,configuration))
draw('az-305','An architecture plan for cloud infrastructure','blue',pair(157,111,1.02,blueprint,259,144,.72,region))
draw('clf-c02','Cloud services and cost estimates','amber',pair(166,110,1.3,cloud(),285,119,1.14,calculator))
draw('focp','Cloud billing data, cost report and optimization decisions','ocean',
  ground+lead('M126 142 200 108 274 142')+at(200,82,.95,cloud())+at(124,150,.78,cylinder(3))+at(276,148,.86,browser(report,true))+
  node(200,108),'')
draw('saa-c03','Connecting cloud services to compute and data','gold',ground+at(192,146,1.05,region)+at(267,72,.95,cloud()))
draw('sap-c03','Traffic across multiple regions','amber',fork+
  at(200,69,1,globe)+at(111,143,.67,region)+at(291,143,.67,region),'')
draw('soa-c03','Resource performance and health','amber',workstation(activity,gauge,1.02))
draw('aws-devops-pro','Delivery pipelines and provisioned instances','amber',
  ground+at(161,99,1.04,browser(releases()))+at(268,129,.8,cloud())+join(228,187))
draw('mla-c02','Training, deploying and monitoring ML and foundation models','amber',
  pair(160,112,1.12,browser(net),276,148,1.04,prediction))
draw('gcp-ace','Provisioning and administering cloud resources','blue',pair(164,114,1.3,cloud(),270,143,1.1,gear))
draw('gcp-cdl','Business metrics for cloud adoption','ocean',pair(251,85,1.06,cloud(),168,128,1.07,browser(report,true)))
draw('gcp-pca','Planning geographically distributed services','blue',pair(154,111,1,blueprint,266,143,1.26,globe))
draw('google-cloud-devops-pro','Measuring reliability across software releases','ocean',
  pair(171,136,1.05,laptop(activity),275,149,.85,pane(160,94,'url(#glass)',releases())))
draw('cba','Developer portal and software catalog','violet',pair(153,107,1.03,catalog,261,155,1,folder))
draw('kcna','Cloud native building blocks','azure',pair(250,84,1.08,cloud(),196,137,.93,mesh))
draw('cka','Administering a cluster from the terminal','blue',pair(172,103,.96,mesh,290,134,.8,browser(terminal('kubectl','get pods'))))
draw('ckad','Packaging application code for containers','indigo',pair(173,117,1.09,container,267,163,1.04,editor('</>')))
draw('cnpa','Self service catalog and deployment targets','blue',pair(166,99,1.04,catalog,258,146,.72,mesh))
draw('cnpe','Provisioning a platform with automated checks','navy',
  ground+at(157,114,.89,volumes)+at(266,135,.96,pane(166,99,'url(#glass)',at(3,5,1,releases()))))
draw('cncf-otca','Distributed trace spans and service dependencies','ocean',workstation(tracesChart,objectTree,.96))
draw('pca-prom','Time series collected from monitored services','coral',ground+
  at(166,120,.97,monitor(activity))+at(276,151,.84,cylinder(2)))
draw('terraform-004','Describing infrastructure with configuration files','indigo',pair(159,112,1.03,browser(code),268,153,.75,mesh)+at(106,165,.86,badge('.tf')))
draw('terraform-advanced','Reusable infrastructure modules and state','violet',pair(217,118,.96,volumes,119,150,.8,browser(diff)))
draw('nutanix-nca','Compute and storage in a single cluster','navy',
  ground+at(200,121,1.15,region)+at(200,67,.86,brick))
draw('nutanix-ncp-mci','Managing a multicloud deployment','ocean',
  ground+lead('M96 60 200 98 304 60M200 98V175')+node(200,98)+
  at(96,65,.84,cloud())+at(304,65,.84,cloud())+at(200,169,.83,server(2)),'')
draw('vmware-vcf-admin','Operating a private cloud foundation','blue',
  pair(148,116,.98,server(3),264,135,.93,cloud(at(0,-3,.46,gear))))
draw('vmware-vcf-architect','Planning virtualized layers and networks','navy',pair(142,111,.91,blueprint,250,142,.72,volumes))
draw('vmware-vvf-admin','Managing virtual machines on a host','slate',ground+
  at(174,118,1.11,server(2))+join(118,70)+at(282,150,.93,gear))

// The roles illustrate a work task, distinct from a subject or exam.
draw('field-role-cloud','Configuring cloud workloads','blue',workstation(topology,cloud(),.94))
draw('field-role-networking','Configuring an edge switch','amber',pair(148,119,.95,monitor(topology),268,158,.74,portsBox()))
draw('field-role-security','Designing controls for a network','teal',pair(168,117,1.12,blueprint,273,143,1.39,shield()))
draw('field-role-ai','Exploring a dataset with a model','violet',pair(157,111,1.12,browser(net),276,152,.79,cylinder(3)))
draw('field-role-development','Working in a shared code repository','azure',portable(code,git,1.07))
draw('field-role-business','Coordinating project work','gold',pair(165,113,1.11,browser(backlog,true),270,151,.9,calendar))
draw('field-monitor','Service monitoring and alerts','ocean',workstation(activity,alarm,1.12))
draw('field-workbench','A certification earned through study and hands-on lab work','blue',studio,'')
draw('field-achievement','Study milestones and a certificate of completion','blue',achievement,'')

// The backgrounds use the matching hue in both themes. Only images near
// the viewport load, with no palette mappings to maintain in the browser.
const swatches={blue:'4889ee',azure:'3295cd',teal:'12a889',indigo:'7872cf',violet:'9663cb',navy:'4c78bd',
  amber:'e28639',gold:'d99532',coral:'d97573',ocean:'299caf',slate:'5c8ca7'}
const rules=[...tints].sort().map(([color,selectors])=>{
  if (!swatches[color]) throw Error('Missing tint for '+color)
  return selectors.sort().join(',\n')+' { --tint: #'+swatches[color]+' }'
})
const css=new URL('../../app/internal/web/static/summit.css',import.meta.url)
const start='/* Begin course tints */'
const end='/* End course tints */'
const original=readFileSync(css,'utf8')
if (!original.includes(start) || !original.includes(end)) throw Error('Missing course tint markers')
writeFileSync(css,original.split(start)[0]+[start,...rules,end].join('\n')+original.split(end)[1])
console.log(used.size+' illustrations')
