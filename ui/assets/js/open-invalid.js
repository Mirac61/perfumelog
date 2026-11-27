// A closed section would hide the field the browser wants to complain about.
document.addEventListener(
  "invalid",
  (event) => {
    const section = event.target.closest("details");
    if (section) section.open = true;
  },
  true,
);
