// Phone photos are larger than the server accepts. Redrawing also bakes in the camera
// rotation, which the server would otherwise lose with the metadata.
const maxPhotoSide = 1200;

async function downscalePhoto(file) {
  const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  const scale = Math.min(1, maxPhotoSide / Math.max(bitmap.width, bitmap.height));

  const canvas = document.createElement("canvas");
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);

  const context = canvas.getContext("2d");
  context.fillStyle = "#fff";
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();

  const blob = await new Promise((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.85));
  if (!blob) {
    throw new Error("canvas gave no image");
  }
  return new File([blob], "foto.jpg", { type: "image/jpeg" });
}

document.addEventListener("change", async (event) => {
  const input = event.target;
  if (!input.matches("input[type=file][data-downscale]") || input.files.length === 0) {
    return;
  }

  const submitButton = input.form.querySelector("[type=submit]");
  const originalLabel = submitButton.textContent;
  submitButton.disabled = true;
  submitButton.textContent = "Foto wird verkleinert …";
  try {
    const transfer = new DataTransfer();
    transfer.items.add(await downscalePhoto(input.files[0]));
    input.files = transfer.files;
  } catch (error) {
    // The original is sent as it is, and the server says what is wrong with it.
    console.warn("photo not downscaled", error);
  } finally {
    submitButton.textContent = originalLabel;
    submitButton.disabled = false;
  }
});
