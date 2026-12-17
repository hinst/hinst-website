const hamburgerMenuButton = document.getElementById('hamburger-menu-button') as HTMLButtonElement;
const hamburgerMenuButtonInner = document.getElementById(
	'hamburger-menu-button-inner'
) as HTMLDivElement;
const hamburgerMenuPopup = document.getElementById('hamburger-menu-popup') as HTMLDivElement;

let hamburgerMenuVisible = false;

function clickOutsideHamburgerMenu(e: PointerEvent) {
	if (!e.target) return;
	const inside = hamburgerMenuPopup.contains(e.target as Node);
	if (!inside) {
		hamburgerMenuVisible = false;
		updateHamburgerMenuVisibility();
	}
}

function updateHamburgerMenuVisibility() {
	if (null == hamburgerMenuButton || null == hamburgerMenuPopup) {
		console.error('Hamburger menu elements are missing found');
		return;
	}
	hamburgerMenuPopup.inert = !hamburgerMenuVisible;
	hamburgerMenuButton.setAttribute('aria-expanded', String(hamburgerMenuVisible));
	if (hamburgerMenuVisible) {
		hamburgerMenuButtonInner.focus({ preventScroll: true });
		hamburgerMenuPopup.style.transform = 'translate(0,0)';
		hamburgerMenuPopup.style.opacity = '1';
		hamburgerMenuPopup.classList.add('ms-box-shadow');
		setTimeout(() => document.addEventListener('click', clickOutsideHamburgerMenu, false));
	} else {
		hamburgerMenuPopup.style.transform = 'translate(-100%, 0)';
		hamburgerMenuPopup.style.opacity = '0';
		hamburgerMenuPopup.classList.remove('ms-box-shadow');
		document.removeEventListener('click', clickOutsideHamburgerMenu, false);
	}
}

function initializeHamburgerMenu() {
	function toggle() {
		hamburgerMenuVisible = !hamburgerMenuVisible;
		updateHamburgerMenuVisibility();
		if (!hamburgerMenuVisible) hamburgerMenuButton.focus();
	}
	hamburgerMenuButton.onclick = toggle;
	hamburgerMenuButtonInner.onclick = toggle;
	hamburgerMenuPopup.onclick = event => {
		if (event.target instanceof Element && event.target.closest('a')) toggle();
	};
	document.addEventListener('keydown', event => {
		if (event.key === 'Escape' && hamburgerMenuVisible) toggle();
	});
}

function highlightCurrentLanguage() {
	const link = hamburgerMenuPopup.querySelector(`a[hreflang="${document.documentElement.lang}"]`);
	link?.classList.replace('ms-outline', 'ms-primary');
}

export function main() {
	if (hamburgerMenuButton && hamburgerMenuPopup) {
		initializeHamburgerMenu();
		highlightCurrentLanguage();
	}
}
