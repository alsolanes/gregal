// Trusted paths drawn on a 100 × 100 grid. Files store the key, never path
// data, markup or remote icon URLs. The same geometry also clips a photo.
export const symbols={
  heart:['Cor','Heart','M50 97C28 81 0 59 0 32C0 5 31-9 50 16C69-9 100 5 100 32C100 59 72 81 50 97Z'],
  sparkle:['Espurna','Sparkle','M50 0C55 35 65 45 100 50C65 55 55 65 50 100C45 65 35 55 0 50C35 45 45 35 50 0Z'],
  diamond:['Rombe','Diamond','M50 0L100 50L50 100L0 50Z'],
  leaf:['Fulla','Leaf','M98 2Q-8 -8 3 95Q30 56 70 33Q31 67 11 99Q104 98 98 2Z'],
  cloud:['Núvol','Cloud','M22 90C-7 90-7 49 15 45C9 22 33 8 48 22C68-9 104 22 91 47C108 57 99 90 79 90Z'],
  teardrop:['Gota','Drop','M50 1C35 24 11 43 11 63C11 111 89 111 89 63C89 43 65 24 50 1Z'],
  blob:['Taca','Organic','M1 43C6 27 33-5 59 1C85 7 110 50 94 79C82 101 38 107 18 89C4 76-3 58 1 43Z'],
  bolt:['Llamp','Lightning','M49 1H90L58 41H88L18 100L38 53H10Z'],
  arrow:['Fletxa','Arrow','M1 34H54V6L100 50L54 94V66H1Z'],
  chevron:['Punta','Chevron','M0 5H53L99 50L53 95H0L46 50Z'],
  quote:['Cometes','Quote marks','M3 84V57C3 27 20 9 44 6L46 22Q27 29 27 50H45V84ZM55 84V57C55 27 72 9 96 6L98 22Q79 29 79 50H97V84Z'],
  speech:['Bafarada','Speech bubble','M13 3H87Q99 3 99 15V66Q99 77 87 77H46L17 99L21 77H13Q1 77 1 65V15Q1 3 13 3Z'],
  pin:['Ubicació','Location','M50 100Q12 64 12 38A38 38 0 0 1 88 38Q88 64 50 100ZM50 23A15 15 0 1 0 50 53A15 15 0 1 0 50 23Z'],
  ticket:['Entrada','Ticket','M0 6H100V37C82 37 82 63 100 63V94H0V63C18 63 18 37 0 37Z'],
  ribbon:['Cinta','Ribbon','M0 12H100L83 50L100 88H0L17 50Z'],
  wave:['Onada','Wave','M0 34Q25 4 50 30T100 26V64Q75 94 50 68T0 72Z'],
  frame:['Marc','Frame','M0 0H100V100H0ZM8 8V92H92V8Z'],
  ring:['Anella','Ring','M50 0A50 50 0 1 1 50 100A50 50 0 1 1 50 0ZM50 13A37 37 0 1 0 50 87A37 37 0 1 0 50 13Z'],
  moon:['Lluna','Moon','M66 3C4 15 38 106 94 68C66 128-17 84 9 28Q24-3 66 3Z'],
  hexagon:['Hexàgon','Hexagon','M25 4H75L100 50L75 96H25L0 50Z'],
  shield:['Escut','Shield','M50 0Q72 14 95 14V47Q93 77 50 100Q7 77 5 47V14Q28 14 50 0Z'],
  plus:['Més arrodonit','Rounded plus','M35 14Q35 0 50 0Q65 0 65 14V35H86Q100 35 100 50Q100 65 86 65H65V86Q65 100 50 100Q35 100 35 86V65H14Q0 65 0 50Q0 35 14 35H35Z'],
  bookmark:['Punt de llibre','Bookmark','M14 0H86V100L50 78L14 100Z'],
  stamp:['Segell','Seal','M50 0L60 8L74 6L80 19L94 25L92 40L100 50L92 60L94 75L80 81L74 94L60 92L50 100L40 92L26 94L20 81L6 75L8 60L0 50L8 40L6 25L20 19L26 6L40 8Z'],
};
export const masks=['heart','diamond','hexagon','blob','cloud','stamp','teardrop','speech','ticket','leaf'];
export function symbolPath(name,width,height){
  const outline=new Path2D(symbols[name][2]);
  const path=new Path2D();
  path.addPath(outline,new DOMMatrix([width/100,0,0,height/100,0,0]));
  return path;
}
