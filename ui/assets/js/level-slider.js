// Keeps the word above a slider in step while it moves. Without script the slider still submits.
document.addEventListener("input", (event) => {
  const slider = event.target;
  if (!slider.dataset.levelWords) return;

  const word = slider.dataset.levelWords.split("|")[slider.value];
  slider.setAttribute("aria-valuetext", word);
  slider.form.querySelector(`output[for="${slider.id}"]`).textContent = word;
});
