// Fill the frame only when the photo has almost the same shape, so bottles stay whole.
function fitPhoto(image) {
  image.style.objectFit = "";

  const frame = image.parentElement;
  if (!frame) return;

  const frameWidth = frame.clientWidth;
  const frameHeight = frame.clientHeight;
  if (!frameWidth || !frameHeight || !image.naturalWidth || !image.naturalHeight) return;

  const frameRatio = frameWidth / frameHeight;
  const imageRatio = image.naturalWidth / image.naturalHeight;
  const closeEnough = Math.abs(imageRatio - frameRatio) / frameRatio <= 0.08;
  if (closeEnough) image.style.objectFit = "cover";
}

function fitAllPhotos() {
  for (const image of document.querySelectorAll("[data-photo-fit=cover]")) {
    fitPhoto(image);
  }
}

for (const image of document.querySelectorAll("[data-photo-fit=cover]")) {
  if (image.complete) fitPhoto(image);
  else image.addEventListener("load", () => fitPhoto(image), { once: true });
}

window.addEventListener("resize", fitAllPhotos, { passive: true });
window.addEventListener("pageshow", fitAllPhotos);
