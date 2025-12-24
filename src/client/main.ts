
document.addEventListener("DOMContentLoaded", () => {
  console.log("Hi");
  let navbar = document.querySelector("[data-navbar]") as HTMLElement;
  let toggle = document.querySelector("[data-navbar-toggle]") as HTMLButtonElement;
  let scrim = document.querySelector("[data-navbar-scrim]") as HTMLElement;

  toggle.addEventListener("click", () => {
    navbar.toggleAttribute("data-open");
  });

  scrim.addEventListener("click", () => {
    navbar.toggleAttribute("data-open");
  });
});

