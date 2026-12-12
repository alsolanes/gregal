// Build the vector mark and raster launcher assets. Requires @resvg/resvg-js 2.6.2.
const {Resvg}=require('@resvg/resvg-js');
const fs=require('node:fs'),path=require('node:path');
const save=(name,data)=>fs.writeFileSync(path.resolve(__dirname,'..',name),data);
const gust='M89 737C245 696 357 631 410 567C307 558 217 529 154 487C131 471 138 440 165 434C464 374 637 253 754 105C772 82 801 84 819 110C905 234 958 398 905 566C837 779 602 911 296 886C270 884 264 854 288 843C378 805 459 758 501 718C383 769 225 798 93 786C64 783 62 744 89 737Z';
const wing='M162 455C419 407 673 254 778 109C731 297 568 442 410 567C306 557 217 529 154 487C143 478 145 461 162 455Z';
const eyes=[[652,526],[792,490]];
const defs='<defs><linearGradient id="g" x1="75%" y1="0%" x2="28%" y2="100%"><stop stop-color="#FFE2A0"/><stop offset=".26" stop-color="#EDBE7E"/><stop offset=".56" stop-color="#E0A458"/><stop offset="1" stop-color="#C98A3A"/></linearGradient><radialGradient id="tile" cx=".72" cy=".1" r="1"><stop stop-color="#22454A"/><stop offset=".65" stop-color="#12272C"/><stop offset="1" stop-color="#0D171C"/></radialGradient></defs>';
const art=(small=false)=>'<path fill="url(#g)" d="'+gust+'"/><path fill="#FFE1A6" opacity=".54" d="'+wing+'"/>'+eyes.map(([x,y])=>'<ellipse fill="#0D1417" cx="'+x+'" cy="'+y+'" rx="'+(small?47:38)+'" ry="64" transform="rotate(13 '+x+' '+y+')"/>').join('');
const svg=body=>'<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024" role="img" aria-label="Gregal">'+defs+body+'</svg>';
const png=(body,size)=>new Resvg(svg(body),{fitTo:{mode:'width',value:size}}).render().asPng();
save('internal/web/app/ventet.svg',svg(art())+'\n');
save('internal/web/app/icon.png',png(art(),256));
const tiles={};
for(const n of [16,20,24,32,40,48,64,96,128,256,512]){
  const scale=n<=32?.99:.87, inset=n<=32?4:32;
  tiles[n]=png('<rect x="'+inset+'" y="'+inset+'" width="'+(1024-2*inset)+'" height="'+(1024-2*inset)+'" rx="232" fill="url(#tile)" stroke="#527176" stroke-width="6"/><g transform="translate('+(512*(1-scale))+' '+(512*(1-scale))+') scale('+scale+')">'+art(n<=32)+'</g>',n);
}
for(const n of [128,256,512])save('desktop/build/icon'+n+'.png',tiles[n]);
for(const n of [16,32,48,128])save('extension/chrome/icons/icon'+n+'.png',tiles[n]);
for(const [file,n] of Object.entries({'favicon.png':128,'app/app-icon.png':512,'app/favicon-32.png':32,'app/addin/icon.png':64,'app/addin/icon-32.png':32}))save('internal/web/'+file,tiles[n]);
const sizes=Object.keys(tiles).map(Number).filter(n=>n<=256);
const header=Buffer.alloc(6+16*sizes.length);
header.writeUInt16LE(1,2);header.writeUInt16LE(sizes.length,4);
let offset=header.length;
sizes.forEach((n,i)=>{
 const start=6+i*16;
 header[start]=header[start+1]=n%256;
 header.writeUInt16LE(1,start+4);header.writeUInt16LE(32,start+6);
 header.writeUInt32LE(tiles[n].length,start+8);header.writeUInt32LE(offset,start+12);
 offset+=tiles[n].length;
});
save('desktop/build/icon.ico',Buffer.concat([header,...sizes.map(n=>tiles[n])]));
module.exports={gust,wing,eyes};

const res='android/app/src/main/res/drawable/';
const eyePaths=eyes.map(([x,y])=>'M'+(x-38)+','+y+'a38,64 0 1,0 76,0a38,64 0 1,0 -76,0Z');
const vector=body=>'<vector xmlns:android="http://schemas.android.com/apk/res/android" xmlns:aapt="http://schemas.android.com/aapt" android:width="108dp" android:height="108dp" android:viewportWidth="108" android:viewportHeight="108">\n    <group android:scaleX="0.058" android:scaleY="0.058" android:translateX="24.4" android:translateY="24.6">\n'+body+'\n    </group>\n</vector>\n';
const adaptive=vector([
 '        <path android:pathData="'+gust+'">',
 '            <aapt:attr name="android:fillColor">',
 '                <gradient android:type="linear" android:startX="750" android:startY="90" android:endX="320" android:endY="900">',
 ...['#FFFFE2A0','#FFEDBE7E','#FFE0A458','#FFC98A3A'].map((c,i)=>'                    <item android:offset="'+[0,.26,.56,1][i]+'" android:color="'+c+'"/>'),
 '                </gradient>',
 '            </aapt:attr>',
 '        </path>',
 '        <path android:fillColor="#8AFFE1A6" android:pathData="'+wing+'"/>',
 ...eyePaths.map((d,i)=>'        <group android:rotation="13" android:pivotX="'+eyes[i][0]+'" android:pivotY="'+eyes[i][1]+'"><path android:fillColor="#0D1417" android:pathData="'+d+'"/></group>'),
].join('\n'));
for(const prefix of ['ic_gregal','ic_gregal_vents']){
 save(res+prefix+'_foreground.xml',adaptive);
 save(res+prefix+'_mono.xml',vector('        <path android:fillColor="#FFFFFFFF" android:fillType="evenOdd" android:pathData="'+gust+eyePaths.join('')+'"/>'));
}
