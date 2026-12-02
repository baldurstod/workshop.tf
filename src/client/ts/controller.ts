
export type ControllerEvent = 'navigateto'
	| 'pageactivated'
	;

// Same as CustomEventInit with required detail
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export interface ControllerEventInit<T = any> extends EventInit {
	detail: T;
}

export class Controller {
	static readonly #eventTarget = new EventTarget();

	static addEventListener(type: 'navigateto', callback: (evt: CustomEvent<string>) => void, options?: AddEventListenerOptions | boolean): void;
	static addEventListener(type: 'pageactivated', callback: (evt: CustomEvent<PageType>) => void, options?: AddEventListenerOptions | boolean): void;

	static addEventListener(type: ControllerEvent, callback: (evt: CustomEvent) => void, options?: AddEventListenerOptions | boolean): void {
		this.#eventTarget.addEventListener(type, callback as (evt: Event) => void, options);
	}

	static dispatchEvent(type: 'navigateto', options: ControllerEventInit<string>): boolean;
	static dispatchEvent(type: 'pageactivated', options: ControllerEventInit<PageType>): boolean;

	static dispatchEvent<T>(type: ControllerEvent, options?: CustomEventInit<T>): boolean {
		return this.#eventTarget.dispatchEvent(new CustomEvent<T>(type, options));
	}

	static removeEventListener(type: ControllerEvent, callback: EventListenerOrEventListenerObject | null, options?: EventListenerOptions | boolean): void {
		this.#eventTarget.removeEventListener(type, callback, options);
	}
}

export type PageType = 'main' | 'upload';
