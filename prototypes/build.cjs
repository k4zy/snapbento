const fs = require('node:fs'), path = require('node:path')
const [src,out] = process.argv.slice(2)
const read = f => fs.readFileSync(f,'utf8')
const {Cards:cards,Counts,Scope} = JSON.parse(read(path.join(src,'results.json')))
const raw = read(path.join(src,'index.html')).replaceAll('&#43;', '+')
const figures = [...raw.matchAll(/<img [^>]*src="(data:image\/(?:jpeg|png);base64,[A-Za-z0-9+/=]+)"/g)]
if(cards.length!==51 || Counts.Changed!==5 || Counts.Unchanged!==46 || figures.length!==61)
  throw Error('Expected full NIA report')
const names = [...raw.matchAll(/<h2>([^<]+)|<summary>([^<]+) · <span/g)]
let n=0
for(const [i,c] of cards.entries()){
  c.name=names[i][1]||names[i][2]
  if(/[<>"]/.test(c.ID) || !c.ID.includes(c.name)) throw Error(c.name)
  for(const p of c.Pictures) p.src=figures[n++][1]
}
const template = read(path.join(__dirname,'review.html'))
function emit(suffix){
  for(const key of 'ABCDE'){
    const html=template.replaceAll('@KEY@',key).replace('@STYLE@',()=>read(path.join(__dirname,key,'layout.css')))
      .replace('@DATA@',()=>JSON.stringify({cards,Scope,compact:!!suffix}).replaceAll('<','\\u003c'))
    const bytes=Buffer.byteLength(html)
    console.log(key+suffix,bytes)
    if(suffix && bytes>524288)throw Error('Over budget')
    fs.writeFileSync(path.join(out,key+suffix+'.html'),html)
  }
}
async function build(){
  fs.mkdirSync(out,{recursive:true})
  emit('')
  const browser=await require('playwright').chromium.launch({executablePath:process.env.CHROME})
  try{
    const page=await browser.newPage({offline:true})
    for(const c of cards)for(const p of c.Pictures){
      p.src=await page.evaluate(async ({p,changed})=>{
        const im=new Image()
        im.src=p.src
        await im.decode()
        if(im.width!==p.Width || im.height!==p.Height) throw Error('Dimensions')
        const canvas=document.createElement('canvas')
        const ratio=Math.min(1,(changed?620:128)/Math.max(im.width,im.height))
        canvas.width=Math.round(im.width*ratio)
        canvas.height=Math.round(im.height*ratio)
        const ctx=canvas.getContext('2d')
        ctx.imageSmoothingQuality='high'
        ctx.drawImage(im,0,0,canvas.width,canvas.height)
        return canvas.toDataURL('image/webp',changed ? .71 : .54)
      },{p,changed:c.Status==='changed'})
    }
    emit('-pr')
  } finally {await browser.close()}
}
build()
