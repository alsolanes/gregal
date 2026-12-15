import { drawPrint, PRINTS } from './design-prints.js';
// Original, resolution-independent illustrations. The five inks are editable
// per layer. Empty parts show the paper or any photo behind the artwork.
function pen(c) {
  function path(d,fill,stroke,width=1) {
    const p=new Path2D(d);
    if(fill){c.fillStyle=fill;c.fill(p);}
    if(stroke){c.lineWidth=width;c.strokeStyle=stroke;c.stroke(p);}
  }
  function oval(x,y,rx,ry,fill,stroke,width=1,r=0) {
    c.beginPath();c.ellipse(x,y,rx,ry,r,0,Math.PI*2);
    if(fill){c.fillStyle=fill;c.fill();}
    if(stroke){c.strokeStyle=stroke;c.lineWidth=width;c.stroke();}
  }
  function box(x,y,w,h,fill) {c.fillStyle=fill;c.fillRect(x,y,w,h);}
  return {path,oval,box};
}

// Landscapes cover the sheet edge to edge. Objects inside each scene
// retain their aspect ratio around their original anchor when reframed.
function preserve(c,x,y,aspect){
  c.save();
  c.translate(x,y);
  c.scale(Math.min(1,1/aspect),Math.min(1,aspect));
  c.translate(-x,-y);
}

function coast(c,[night,sea,tide,red,paper],aspect){
  const {path,oval,box}=pen(c);
  preserve(c,335,570,aspect);
  oval(335,555,184,184,red);
  c.restore();
  // High clouds and the far shore.
  path('M0 538H80L122 525H242L273 540H421L344 553H0M294 598L371 583H472L505 595H608L528 602Z',paper);
  path('M0 653L90 593L174 604L248 643L292 644L383 683L440 670L480 682L535 660L606 656L720 717H0Z',tide);
  path('M0 670L62 650L108 659L145 650L171 666L224 673L262 697L310 704H0Z',sea);
  box(0,703,1080,647,sea);
  path('M0 720H688L425 727H90L0 733M68 749L250 737L537 750L299 754L320 763L134 765L211 755ZM0 926L271 902L141 922L530 905L0 956ZM0 1000L300 970L208 989L395 978L289 1000L0 1039Z',tide);
  path('M234 715H430L295 724M280 738L358 736L394 741L304 742M464 788L808 767L680 785L885 788L434 810L614 794M69 849L293 832L226 846L340 843L178 859M0 783L132 778L0 790M36 974L111 960L215 957Z',paper);
  // Lighthouse and keeper's house.
  preserve(c,760,591,aspect);
  path('M709 597L732 426H791L811 597Z',paper);
  path('M778 426L791 426L811 597L767 603Z',tide);
  box(726,422,72,17,night);box(735,384,53,38,night);
  box(743,390,18,24,paper);box(767,390,12,24,tide);
  path('M724 383L761 355L798 383Z',red);
  path('M761 340V360M717 401V427H805V401H717',null,night,4);
  for(let i=0;i<3;i++)box(747-i*2,463+42*i,10,19,night);
  box(795,550,134,52,paper);box(895,550,46,52,tide);
  path('M779 554L811 523H910L941 554Z',red);
  box(814,565,14,24,night);box(852,565,14,24,night);
  c.restore();
  // Sunlit strata, dark faces, coves and rock pools.
  path('M1080 521L1045 539L1004 531L942 580L890 575L831 564L795 583L755 572L705 584L653 581L612 617L578 620L560 658L524 663L497 705L462 725L494 735L529 730L565 745L639 739L685 777L1080 853Z',night);
  path('M1031 545L919 646L872 646L814 719L868 681L935 671L989 609L1033 575L1080 570V523ZM904 597L820 597L746 651L699 658L641 705L723 632L756 585L782 591L843 571ZM700 596L614 648L570 705L656 658L693 628Z',tide);
  path('M1080 648L971 690L935 689L878 735L794 752L745 792L666 800L603 840L556 834L489 886L416 896L380 922L278 936L229 958L333 955L403 966L289 996L108 1012L0 1052V1350H1080Z',night);
  path('M1080 703L973 708L948 747L1001 717L1037 729L942 787L888 802L814 858L934 815L906 862L999 778L1041 771L1080 744ZM887 757L836 769L802 791L754 794L700 834L779 805L804 809ZM724 817L662 837L568 922L652 870L689 856L734 854L706 843ZM562 857L519 873L465 934ZM329 975L447 952L502 931L454 970L368 981L285 1009L181 1016ZM0 1061L236 1026L171 1047L294 1032L232 1063L131 1062L0 1088Z',sea);
  path('M1080 787L1034 808L960 887L1049 843L1080 839ZM600 916L462 1008L350 1049L423 1036L390 1059L509 997ZM900 899L832 917L755 965L807 949ZM727 870L703 884L699 907L683 924L746 871Z',tide);
  // Lateen sails and their reflections.
  preserve(c,198,880,aspect);
  path('M130 882H262L228 903H159Z',night);
  path('M198 745V877H139ZM207 774L245 877H207ZM101 910L190 907L257 909L149 916ZM477 818L546 816L487 824L418 825Z',paper);
  path('M198 745V880',null,night,4);
  path('M198 745L162 752L198 758Z',red);
  c.restore();
  for(const [x,y,s] of [[525,418,1],[601,393,.63],[576,476,.55],[127,352,.52],[85,381,.35]]){
    preserve(c,x,y,aspect);c.translate(x,y);c.scale(s,s);
    path('M-42 -12Q-15 -13 0 0Q15 -23 43 -22Q12 -14 2 9Q-19 -9 -42 -12Z',night);
    c.restore();
  }
}

function record(c,[ink,vinyl,orange,cream,lemon],aspect){
  const {path,oval,box}=pen(c);
  box(0,480,1080,870,ink);
  preserve(c,704,771,aspect);c.translate(704,771);c.rotate(-.25);
  oval(0,0,488,488,vinyl);
  for(let i=0;i<27;i++){
    c.beginPath();const r=216+i*9;
    c.arc(0,0,r,.63,2.7);c.moveTo(-r*.962,-r*.274);c.arc(0,0,r,3.42,5.1);
    c.lineWidth=i%8?1.5:5;c.strokeStyle=ink;c.stroke();
  }
  oval(0,0,192,192,orange);oval(0,0,155,155,null,cream,2);
  path('M-152 0A152 152 0 0 1 152 0H-152',lemon);
  oval(0,0,30,30,vinyl);oval(0,0,14,14,cream);
  c.restore();
  preserve(c,179,620,aspect);c.translate(179,620);
  for(let i=0;i<12;i++){box(-165,-10,330,20,lemon);c.rotate(Math.PI/12);}
  c.restore();
  preserve(c,0,894,aspect);
  path('M0 817H95L135 864V966H162L162 846L112 789H0Z',cream);
  oval(148,967,56,56,cream);oval(148,967,21,21,orange);c.restore();
}

function citrus(c,[leaf,fruit,sun,pith,green],aspect){
  const {path,oval,box}=pen(c);
  preserve(c,540,755,aspect);
  path('M451 1053Q84 845 164 389Q351 824 927 738Q804 898 451 1053Z',leaf);
  path('M401 970Q71 863 -83 927Q185 1110 401 970M582 758Q718 341 1083 409Q939 757 582 758Z',green);
  path('M539 792Q708 512 966 455M352 971L57 937',null,pith,5);
  oval(370,701,283,265,fruit,null,1,-.38);
  path('M376 460Q297 388 287 329L301 314L396 452Z',leaf);
  path('M392 463Q351 282 735 306Q690 456 392 463Z',leaf);
  path('M386 458Q500 347 658 333',null,pith,5);
  for(let i=0;i<19;i++)oval(178+(i*53)%176,547+(i*43)%162,5,8,sun,null,1,.5);
  c.save();c.translate(706,884);c.rotate(.32);
  oval(0,0,294,294,fruit);oval(0,0,268,268,pith);
  for(let i=0;i<10;i++){
    path('M23 -19Q177 -82 223 -65Q258 -42 236 46Q228 75 172 56L23 14Q12 0 23 -19Z',i%3?sun:fruit);
    path('M48 -6L195 -29L95 -8ZM55 9L207 30L101 9Z',pith);
    c.rotate(Math.PI/5);
  }
  c.restore();
  c.restore();
  box(50,1195,980,3,leaf);
}

function garden(c,[blue,peach,rose,leaf,white],aspect){
  const {path,oval}=pen(c);
  for(const [x,y,r,a,b] of [[61,346,175,blue,peach],[497,80,224,rose,white],[960,199,196,peach,blue],[949,904,184,blue,white],[149,1064,256,rose,peach],[589,1301,182,peach,blue]]){
    preserve(c,x,y,aspect);c.translate(x,y);c.scale(r/175,r/175);c.rotate(x*.01);
    path('M66 110Q125 222 248 185Q211 106 66 110M-110 -60Q-218 -55 -224 -193Q-121 -196 -110 -60Z',leaf);
    for(let i=0;i<9;i++){oval(95,0,88,41,a);c.rotate(Math.PI*2/9);}
    oval(0,0,58,58,b);oval(0,0,29,29,white);
    c.restore();
  }
  for(const [x,y] of [[242,242],[763,298],[343,868],[762,1147],[990,515],[75,715]]){
    preserve(c,x,y,aspect);c.translate(x,y);
    path('M0 -63Q8 -5 43 0Q8 8 0 60Q-9 10 -41 0Q-8 -6 0 -63Z',blue);
    c.restore();
  }
}

function ribbon(c,[paper,cyan,lemon,pink,blue],aspect){
  const {oval,box}=pen(c);
  c.save();c.translate(537,792);c.rotate(-.87);
  for(let i=0;i<50;i++){
    const f=i/49;
    oval(0,-60+170*f,516-236*f,166+147*f,null,i%9===0?cyan:paper,3,f*2.65);
  }
  c.restore();
  preserve(c,786,553,aspect);
  oval(786,553,111,111,lemon);
  oval(786,553,53,53,blue);
  c.restore();
  preserve(c,274,999,aspect);
  oval(274,999,73,73,cyan);
  c.restore();
  preserve(c,894,1050,aspect);
  box(820,1040,155,36,pink);box(880,980,36,155,pink);
  c.restore();
}

const painters={coast,record,citrus,garden,ribbon};
export function illustration(c,l){
  if(PRINTS.includes(l.art))return drawPrint(c,l);
  c.save();c.scale(l.w/1080,l.h/1350);c.beginPath();c.rect(0,0,1080,1350);c.clip();
  painters[l.art](c,l.colors,(l.w/1080)/(l.h/1350));
  c.restore();
}
