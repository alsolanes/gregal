package tools

import "fmt"

const jsCoverFraming = `  // Match a simple object-fit:cover viewport to the original artwork.
  // Never read image pixels, alt text, CSS URLs or form contents.
  const sourceFraming = (img, box, css) => {
    const pos = css.objectPosition.split(/\s+/);
    if (pos.length!==2 || !pos.every(v=>/^[\d.]+%$/.test(v) && parseFloat(v)<=100)) return;
    if (img.clientWidth!==img.offsetWidth || img.clientHeight!==img.offsetHeight ||
        [css.paddingTop,css.paddingBottom,css.paddingLeft,css.paddingRight].some(v=>parseFloat(v)>0)) return;
    // The projected rectangle still describes the crop for translations
    // and uniform positive scale. Skip rotations, flips and 3D projections.
    let layer=img;
    for(let depth=0;layer && depth<16;depth++,layer=layer.parentElement){
      const s=layer===img ? css : getComputedStyle(layer);
      if (s.rotate!=='none' || s.scale!=='none' || s.perspective!=='none' || s.offsetPath!=='none') return;
      if(s.transform==='none')continue;
      if(!s.transform.startsWith('matrix('))return;
      const [a,b,c,d]=s.transform.slice(7,-1).split(',').map(Number);
      if(!(a>0 && a===d && b===0 && c===0))return;
    }
    if(layer)return;
    if (img.checkVisibility && !img.checkVisibility({opacityProperty:true,visibilityProperty:true})) return;
    const left=Math.max(0,box.left), right=Math.min(w,box.right);
    const top=Math.max(0,box.top), bottom=Math.min(innerHeight,box.bottom);
    if (right-left < w*.5 || bottom-top < innerHeight*.25) return;
    const scale=Math.max(box.width/img.naturalWidth,box.height/img.naturalHeight);
    const width=img.naturalWidth*scale, height=img.naturalHeight*scale;
    const srcLeft=box.left+(box.width-width)*parseFloat(pos[0])/100;
    const srcTop=box.top+(box.height-height)*parseFloat(pos[1])/100;
    const x=v=>Math.round(100*(v-srcLeft)/width), y=v=>Math.round(100*(v-srcTop)/height);
    const region=(l,t,r,b)=>({left:x(l),top:y(t),right:x(r),bottom:y(b)});
    const frame=region(left,top,right,bottom);
    // Hit testing misses non-interactive overlays. Report only substantial
    // backgrounds found in front of this same image at several points.
    const areas=new Map();
    for (const v of [.35,.5,.65]) {
      for (let u=.05;u<1;u+=.1) {
        const layers=document.elementsFromPoint(left+u*(right-left),top+v*(bottom-top));
        const i=layers.indexOf(img);
        if(i<=0) continue;
        for(const e of layers.slice(0,Math.min(i,16))){
          if(e.contains(img))continue;
          if(!areas.has(e)){
            const r=e.getBoundingClientRect(), l=Math.max(left,r.left), t=Math.max(top,r.top);
            const end=Math.min(right,r.right), base=Math.min(bottom,r.bottom);
            const large=end-l>=(right-left)*.18 && base-t>=(bottom-top)*.3;
            areas.set(e,large && solidLayer(e) ? {area:region(l,t,end,base),hits:0} : null);
          }
          const overlay=areas.get(e);
          if(overlay && ++overlay.hits>=4)return {frame,overlay:overlay.area};
        }
      }
    }
    if(frame.right-frame.left<=65 || frame.bottom-frame.top<=65)return {frame};
  };
`

// Map a CSS cover crop back to the full illustration. Values are
// percentages only. Neither hit tests nor a crop imply a design defect.
type frameArea struct{ Left, Top, Right, Bottom int }

func (a frameArea) valid() bool {
	return a.Left >= 0 && a.Left < a.Right && a.Right <= 100 && a.Top >= 0 && a.Top < a.Bottom && a.Bottom <= 100
}

type coverFrame struct {
	Frame   frameArea
	Overlay *frameArea
}

func (m *coverFrame) note() string {
	if m == nil || !m.Frame.valid() {
		return ""
	}
	f := m.Frame
	result := fmt.Sprintf(" · large cover image, original source in viewport x=%d–%d%% y=%d–%d%%", f.Left, f.Right, f.Top, f.Bottom)
	if a := m.Overlay; a != nil {
		if !a.valid() || a.Left < f.Left || a.Top < f.Top || a.Right > f.Right || a.Bottom > f.Bottom {
			return ""
		}
		return result + fmt.Sprintf(", foreground background sampled over x=%d–%d%% y=%d–%d%%. Compare with the subject in the original before repositioning the image or controls", a.Left, a.Right, a.Top, a.Bottom)
	}
	if f.Right-f.Left > 65 && f.Bottom-f.Top > 65 {
		return ""
	}
	return result + ". Compare the subject with the crop edges before changing object-position"
}
