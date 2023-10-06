window.addEventListener('scroll', function() {
    const header = document.querySelector('header')
    const scrollPosition = window.scrollY

    if(scrollPosition > 0) {
        header.classList.add('sticky')
    } else {
        header.classList.remove('sticky')
    }
})

var themeIcon = document.getElementById("theme-toggle")
var logoIcon = document.getElementById("logo")

themeIcon.onclick = function() {
    document.body.classList.toggle("light-theme")

    if(document.body.classList.contains("light-theme")) {
        themeIcon.src = "./app/assets/icons8-lune-96.png"
        logoIcon.src = "./app/assets/logo-dark.png"
    } else {
        themeIcon.src = "./app/assets/icons8-soleil-96.png"
        logoIcon.src = "./app/assets/logo-light.png"
    }
}
