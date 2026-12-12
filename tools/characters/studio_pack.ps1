# Package the eight Blender frames as a still and a lossless-alpha 4x2 WebP atlas.
$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot/../.."
$dest = 'android/app/src/main/res/drawable-nodpi'
New-Item -ItemType Directory -Force $dest | Out-Null
foreach ($wind in 'gregal','tramuntana','mestral','xaloc','ponent','marinada','migjorn','llevant') {
    ffmpeg -loglevel error -y -i "output/cast/${wind}_0.png" -quality 92 "$dest/plush_$wind.webp"
    if ($LASTEXITCODE) { throw $wind }
    ffmpeg -loglevel error -y -i "output/cast/${wind}_%d.png" -vf "tile=4x2" -frames:v 1 -quality 88 "$dest/plush_${wind}_motion.webp"
    if ($LASTEXITCODE) { throw $wind }
}
