import { I18n, createElement, createShadowRoot, documentStyle, hide, show } from 'harmony-ui';
import applicationCSS from '../../css/application.css';
import htmlCSS from '../../css/html.css';
import varsCSS from '../../css/vars.css';
import { Controller } from '../controller';

documentStyle(htmlCSS);
documentStyle(varsCSS);

export class ApplicationPanel {
	#shadowRoot?: ShadowRoot;
	#htmlMain?: HTMLElement;
	#htmlGotoMain?: HTMLElement;
	#htmlGotoUpload?: HTMLElement;

	constructor() {
		this.#initHTML();
		Controller.addEventListener('pageactivated', (event) => {
			hide(this.#htmlGotoUpload);
			hide(this.#htmlGotoMain);
			switch (event.detail) {
				case 'main':
					show(this.#htmlGotoUpload);
					break;
				case 'upload':
					show(this.#htmlGotoMain);
					break;
			}
		});
	}

	#initHTML(): HTMLElement {
		if (!this.#shadowRoot) {
			this.#shadowRoot = createShadowRoot('div', {
				parent: document.body,
				adoptStyle: applicationCSS,
				childs: [
					createElement('div', {
						class: 'header',
						childs: [
							this.#htmlGotoMain = createElement('div', {
								class: 'header-link',
								i18n: '#item_list',
								$click: () => Controller.dispatchEvent('navigateto', { detail: '' }),
							}),
							this.#htmlGotoUpload = createElement('div', {
								class: 'header-link',
								i18n: '#upload_your_items',
								$click: () => Controller.dispatchEvent('navigateto', { detail: 'upload' }),
							}),
						]
					}),
					this.#htmlMain = createElement('div', {
						class: 'main',
					}),
					createElement('div', {
						class: 'footer',
					}),
				],
			});
			I18n.observeElement(this.#shadowRoot);
		}
		return this.#shadowRoot?.host as HTMLElement;
	}

	get htmlElement(): HTMLElement {
		this.#initHTML()
		return this.#htmlMain!;
	}

	get shadowRoot(): ShadowRoot {
		if (!this.#shadowRoot) {
			this.#initHTML();
		}
		return this.#shadowRoot!;
	}
}
