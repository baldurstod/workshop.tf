import { CanvasAttributes, CanvasLayout, CanvasView, Graphics, KvElement, KvReader, PathPrefixRepository, Repositories, ZipRepository } from 'harmony-3d';
import { addNotificationI18n, NotificationType, Page, ShortcutHandler } from 'harmony-browser-utils';
import { JSONObject } from 'harmony-types';
import { createElement, createShadowRoot, defineHarmonyInput, display, HarmonyEventListener, hide, HTMLHarmonyInputElement, show, updateElement } from 'harmony-ui';
import { fetchApi, fileToBase64 } from 'harmony-utils';
import { Tf2CharacterManager, Tf2CharacterToClass, Tf2Class, Tf2ItemTemplate, WORKSHOP_UGC_IMG_PREFIX } from 'loadout';
import uploadCSS from '../../css/upload.css';
import { WORKSHOP_URL } from '../constants';
import { Controller } from '../controller';
import { loadoutScene } from '../loadout/scene';

type Stage = 'unlogged' | 'logged' | 'selectstyle' | 'uploading';
type UploadStage = 'unknown' | 'ready' | 'uploading' | 'success' | 'failure';

const UPLOAD_CANVAS = 'upload_canvas';
const UPLOAD_LAYOUT = 'upload';

export class UploadPage extends Page {
	#shadowRoot?: ShadowRoot;
	#htmlSits?: HTMLDivElement;
	#htmlItemList?: HTMLDivElement;
	#htmlStyleSelector?: HTMLDivElement;
	#htmlStyleSelectorItem?: HTMLDivElement;
	#htmlStyleSelectorStyles?: HTMLDivElement;
	#htmlUpload?: HTMLDivElement;
	#htmlUploadItem?: HTMLDivElement;
	#htmlDeleteItemButton?: HTMLButtonElement;
	#htmlStyleTitle?: HTMLHarmonyInputElement;
	#htmlUploadButton?: HTMLDivElement;
	#htmlUploadButtonLabel?: HTMLSpanElement;
	#htmlUploadLink?: HTMLAnchorElement;
	#htmlFileContainer?: HTMLDivElement;
	#uploadCanvas: CanvasAttributes | null = null;
	#htmlCanvas!: HTMLCanvasElement;
	//#isLogged = false;
	#items: JSONObject[] = [];
	#uploadedItems: JSONObject[] = [];
	#selectedItem?: JSONObject;
	#selectedStyle: number | null = null;
	#selectedFile: File | null = null;
	#uploadReady = false;
	#uploading = false;
	#stage: Stage = 'unlogged';
	#uploadStage: UploadStage = 'unknown';
	//#files = new Map2<string, string, File>();
	#intervalId = -1;

	constructor() {
		super('upload');
		defineHarmonyInput();
		//this.htmlElement.append('UploadPage');

		document.addEventListener('dragover', event => {
			event.stopPropagation();
			event.preventDefault();
			if (event.dataTransfer) {
				if (this.#stage === 'uploading') {
					event.dataTransfer.dropEffect = 'copy';
				} else {
					event.dataTransfer.dropEffect = 'none';
				}
			}
		});
		document.addEventListener('drop', event => {
			event.stopPropagation();
			event.preventDefault();
			this.#prepareFiles(event.dataTransfer?.files)
		});
	}

	override async activated(): Promise<void> {
		Controller.dispatchEvent('pageactivated', { detail: 'upload' });

		if (await this.#updateMyItems()) {
			this.#setStage('logged');
		} else {
			this.#setStage('unlogged');
		}

		await Tf2CharacterManager.selectCharacter(Tf2Class.None, loadoutScene, 0);
	}

	async #updateMyItems(): Promise<boolean> {
		const { response } = await fetchApi<JSONObject>(WORKSHOP_URL, 'get-my-items', 1);

		if (response.success) {
			this.#items = (response.result!.items as JSONObject[] | undefined) ?? [];
			this.#uploadedItems = (response.result!.uploaded as JSONObject[] | undefined) ?? [];
			return true;
		} else {
			this.#items = [];
			this.#uploadedItems = [];
			return false;
		}
	}

	override async deactivated(): Promise<void> { }

	#setStage(stage: Stage): void {
		this.#stage = stage;
		this.#refreshHTML();
	}

	#setUploadStage(uploadStage: UploadStage): void {
		this.#uploadStage = uploadStage;
		this.#refreshHTML();
	}

	#initHTML(): void {
		if (this.#shadowRoot) {
			return;
		}

		this.#uploadCanvas = Graphics.addCanvas({
			name: UPLOAD_CANVAS,
			layouts: [
				new CanvasLayout(UPLOAD_LAYOUT,
					[
						new CanvasView({
							name: 'main',
							scene: loadoutScene,
						}),
					],
				),
			],
			autoResize: true,
			useLayout: UPLOAD_LAYOUT,
		});

		if (this.#uploadCanvas) {
			this.#htmlCanvas = this.#uploadCanvas.canvas;
			ShortcutHandler.addContext('3dview', this.#htmlCanvas);
		} else {
			// TODO: display error
		}

		this.#shadowRoot = createShadowRoot('div', {
			adoptStyle: uploadCSS,
			childs: [
				this.#htmlSits = createElement('div', {
					hidden: true,
					child: createElement('img', {
						src: './img/sits_02.png',
						class: 'sits',
						$click: () => this.#steamSignin(),
					}),
				}),
				this.#htmlItemList = createElement('div', { class: 'items', hidden: true, }),
				this.#htmlStyleSelector = createElement('div', {
					class: 'select-style',
					hidden: true,
					childs: [
						createElement('div', {
							childs: [
								createElement('div', {
									class: 'back-button',
									i18n: '#back_to_the_item_list',
									$click: () => this.#setStage('logged'),
								}),
								this.#htmlStyleSelectorItem = createElement('div'),
								this.#htmlStyleSelectorStyles = createElement('div', {
									class: 'styles',
								}),
							]
						}),
						createElement('div', {
							class: 'viewer',
							child: this.#htmlCanvas,
						}),
					]
				}),
				this.#htmlUpload = createElement('div', {
					class: 'upload',
					hidden: true,
					childs: [
						createElement('div', {
							class: 'upload-item',
							childs: [
								createElement('div', {
									class: 'back-button',
									i18n: '#back_to_the_item_list',
									$click: () => this.#setStage('logged'),
								}),
								this.#htmlUploadItem = createElement('div'),
								this.#htmlDeleteItemButton = createElement('button', {
									i18n: '#delete_item',
									$click: () => this.#deleteStyle(),
								}),

								this.#htmlStyleTitle = createElement('harmony-input', {
									class: 'style-title',
									i18n: '#name',
									//$change: (event: InputEvent) => this.#changeStyleTitle((event.target as HTMLInputElement).value),
								}),
								this.#htmlUploadButton = createElement('div', {
									class: 'upload-button',
									hidden: true,
									childs: [
										this.#htmlUploadButtonLabel = createElement('span', {
											i18n: '#upload',
										}),
									],
									$click: () => this.#upload(),
								}),
								this.#htmlUploadLink = createElement('a', {
									hidden: true,
									target: '_blank',
								}),
								this.#htmlFileContainer = createElement('div', {
									class: 'file-container',
								}),
								createElement('div', {
									class: 'file-drop',
									childs: [
										createElement('input', {
											type: 'file',
											'@accept': 'application/zip',
											$change: (event: Event) => {
												event.stopPropagation();
												event.preventDefault();
												this.#prepareFiles((event.target as HTMLInputElement).files)
											},
										}),
										createElement('span', {
											i18n: '#drop_or_select_a_file',
										}),
									]
								}),
							]
						}),
						createElement('div', {
							class: 'viewer',
							child: this.#htmlCanvas,
						}),
					],
				}),
			],
		});
	}

	#refreshHTML(): void {
		this.#initHTML();
		display(this.#htmlSits, this.#stage === 'unlogged');
		display(this.#htmlItemList, this.#stage === 'logged');
		display(this.#htmlStyleSelector, this.#stage === 'selectstyle');
		display(this.#htmlUpload, this.#stage === 'uploading');

		this.#htmlItemList!.replaceChildren();

		for (const item of this.#items) {
			createItem(item, this.#htmlItemList!, () => this.#selectItem(item));
		}

		this.#htmlStyleSelectorItem?.replaceChildren();
		this.#htmlStyleSelectorStyles?.replaceChildren();
		this.#htmlUploadItem?.replaceChildren();
		if (this.#selectedItem) {
			createItem(this.#selectedItem, this.#htmlStyleSelectorItem!);
			const styles = this.#getStyles(this.#selectedItem);
			console.info(styles);

			for (const [style, title] of styles) {
				createStyle(style, title, this.#htmlStyleSelectorStyles!, () => this.#selectStyle(style));
			}
			createStyle(null, null, this.#htmlStyleSelectorStyles!, () => this.#selectStyle(styles.size));

			updateElement(this.#htmlDeleteItemButton, {
				i18n: styles.size > 1 ? '#delete_style' : '#delete_item',
			});

			if (this.#selectedStyle !== null) {
				// Only display the delete item button if the style is the last style
				display(this.#htmlDeleteItemButton, styles.has(this.#selectedStyle) && this.#selectedStyle == styles.size - 1);
				// Only display the style rename for secondary styles
				display(this.#htmlStyleTitle, this.#selectedStyle > 0);
				const title = styles.get(this.#selectedStyle);
				const itemTitle = `${this.#selectedItem.title as string} (style ${this.#selectedStyle})`;
				this.#htmlStyleTitle!.value = title ?? itemTitle;
			}
			//const title = this.#htmlStyleTitle

			// Create the item on top of the upload stage
			createItem(this.#selectedItem, this.#htmlUploadItem!);
		}

		show(this.#htmlUploadButton);
		hide(this.#htmlUploadLink);
		switch (this.#uploadStage) {
			case 'ready':
				updateElement(this.#htmlUploadButtonLabel, {
					i18n: '#upload',
				});
				break;
			case 'success':
				show(this.#htmlUploadLink);
				const url = `${WORKSHOP_URL}${this.#selectedItem!.publishedfileid}/${this.#selectedStyle!}`;
				updateElement(this.#htmlUploadButtonLabel, {
					i18n: '#success',
				});
				updateElement(this.#htmlUploadLink, {
					href: url,
					innerText: url,
				});
				break;
			case 'failure':
				updateElement(this.#htmlUploadButtonLabel, {
					i18n: '#failure',
				});
				break;
			case 'unknown':
				hide(this.#htmlUploadButton);
				break;
		}

	}

	#getStyles(item: JSONObject): Map<number, string> {
		const styles = new Map<number, string>();
		for (const uploaded of this.#uploadedItems ?? []) {
			if (uploaded.publishedfileid === item.publishedfileid) {
				styles.set(uploaded.style as number, uploaded.title as string);
			}
		}
		return styles;
	}

	#steamSignin(): void {
		document.location = '/openid';
	}

	#selectItem(item: JSONObject): void {
		console.info('item selected:', item);
		this.#selectedItem = item;
		this.#selectedStyle = null;
		this.#selectedFile = null;
		this.#setUploadReady(false);
		this.#setUploadStage('unknown');

		const styles = this.#getStyles(this.#selectedItem);
		if (styles.size) {
			// Go tot the style selector
			this.#selectedStyle = null;
			this.#setStage('selectstyle');
		} else {
			//No style uploaded, go straight to the upload page
			this.#selectStyle(0);
		}
	}

	#selectStyle(style: number): void {
		console.info('style selected:', style);
		this.#selectedStyle = style;
		this.#selectedFile = null;
		this.#setUploadReady(false);
		this.#setUploadStage('unknown');
		this.#htmlFileContainer?.replaceChildren();
		this.#setStage('uploading');
	}

	async #deleteStyle(): Promise<void> {
		const { response } = await fetchApi<JSONObject>(WORKSHOP_URL, 'delete-style', 1, {
			publishedfileid: this.#selectedItem!.publishedfileid,
			style: this.#selectedStyle!,
		});

		if (response.success) {
			await this.#updateMyItems();
			addNotificationI18n('#style_successfully_deleted', NotificationType.Success, 5);
		} else {
			addNotificationI18n('#failed_to_delete_item', NotificationType.Error, 5);
		}
		this.#selectItem(this.#selectedItem!);
	}

	/* TODO: remove
	#changeStyleTitle(title: string): void {
		throw new Error("TODO");
	}
	*/

	async #prepareFiles(files: FileList | undefined | null): Promise<void> {
		if (!files || this.#stage !== 'uploading') {
			return;
		}

		if (!this.#selectedItem) {
			return;
		}

		this.#htmlFileContainer?.replaceChildren();

		for (const file of files) {
			// TODO: check warning if several files
			//this.#files.set(this.#selectedItem.publishedfileid as string, file.name, file);
			this.#selectedFile = file;
		}

		console.info(this.#selectedFile);
		this.#prepareFiles2();
	}

	async #prepareFiles2(): Promise<void> {
		this.#setUploadReady(false);
		this.#setUploadStage('unknown');
		if (!this.#selectedFile || this.#stage !== 'uploading') {
			return;
		}

		console.info(this.#selectedFile);

		let zipRepo = new ZipRepository('upload', this.#selectedFile);
		const r = await zipRepo.getFileList();
		if (r.error) {
			return;
		}

		for (const child of r.root!.getAllChilds()) {
			if (!child.isDirectory()) {
				if (child.getName().endsWith('.zip')) {
					const response = await zipRepo.getFile(child.getName());
					if (!response.error) {
						zipRepo = new ZipRepository('upload', response.file!);
						break;
					}
				}
			}
		}

		const textResponse = await zipRepo.getFileAsText('manifest.txt');

		if (textResponse.error) {
			return;
		}

		const repo = new PathPrefixRepository('upload', zipRepo, 'game')

		Repositories.addRepository(repo);

		console.info(textResponse);

		const root = new KvReader().readText(textResponse.text!);
		console.info(root);
		if (!root) {
			return;
		}
		const modelPlayer = root.getValue('importsession.itemschema.model_player') as string | undefined;
		const modelPlayerPerClass = root.getValue('importsession.itemschema.model_player_per_class') as KvElement | undefined;
		const usedByClasses = root.getValue('importsession.itemschema.used_by_classes') as KvElement | undefined;
		console.info(modelPlayer, modelPlayerPerClass);
		if (!usedByClasses || (!modelPlayer && !modelPlayerPerClass)) {
			return;
		}


		const template = JSON.parse(JSON.stringify(root.getValue('importsession.itemschema'))) as JSONObject;
		template.repository = 'upload';
		console.info('item template', template);

		const item = new Tf2ItemTemplate('preview', template);

		let htmlPreview: HTMLElement;
		createElement('div', {
			parent: this.#htmlFileContainer,
			class: 'upload-file',
			childs: [
				createElement('div', {
					class: 'file-name-size',
					childs: [
						createElement('div', {
							class: 'file-name',
							innerText: this.#selectedFile.name,
						}),
						createElement('div', {
							class: 'file-size',
							innerText: String(this.#selectedFile.size),
						}),
					],
				}),
				htmlPreview = createElement('div', {
					class: 'preview-classes',
				}),
			],
		});

		for (const used in usedByClasses) {
			const value = usedByClasses.getValue(used);
			if (value !== '1') {
				continue;
			}

			const path = (modelPlayerPerClass?.getValue(used) as string | undefined) ?? modelPlayer;
			if (!path) {
				console.warn(`No model for class ${used}`);
				continue;
			}

			createElement('div', {
				parent: htmlPreview,
				i18n: {
					innerText: '#preview_with_class',
					values: {
						class: used,
					}
				},
				$click: () => this.#previewClass(used, path, item),
			});
		}

		/*
		const model = await Source1ModelManager.createInstance('upload', modelPlayer, true);
		console.info(model);
		if (model) {
			loadoutScene.addChild(model);
		}
		*/

		this.#setUploadReady(true);
		this.#setUploadStage('ready');
	}

	#setUploadReady(ready: boolean): void {
		//display(this.#htmlUploadButton, ready);
		this.#uploadReady = ready;
		if (ready) {
			updateElement(this.#htmlUploadButtonLabel, {
				i18n: '#upload',
			});
		}
	}

	#setUploading(uploading: boolean): void {
		this.#uploading = uploading;
		clearInterval(this.#intervalId);
		if (uploading) {
			const start = performance.now();
			this.#intervalId = setInterval(() => {
				//console.info(((performance.now() - start)));
				//console.info(((performance.now() - start) / 10) % 4);
				//this.#htmlUploadButtonHourglass!.style.setProperty('--rotation', `${Math.round((performance.now() - start)) / 100}deg`);

				updateElement(this.#htmlUploadButtonLabel, {
					i18n: {
						innerText: '#uploading%',
						values: {
							uploading: '.'.repeat(((performance.now() - start) / 500) % 4),
						}
					},
				});
			}, 100) as unknown as number;
		} else {
			updateElement(this.#htmlUploadButtonLabel, {
				i18n: '#upload',
			});
		}
	}

	/*
	#setUploadSuccessful(successful: boolean): void {
		this.#uploading = uploading;
		clearInterval(this.#intervalId);
		if (uploading) {
			const start = performance.now();
			this.#intervalId = setInterval(() => {
				//console.info(((performance.now() - start)));
				//console.info(((performance.now() - start) / 10) % 4);
				//this.#htmlUploadButtonHourglass!.style.setProperty('--rotation', `${Math.round((performance.now() - start)) / 100}deg`);

				updateElement(this.#htmlUploadButtonLabel, {
					i18n: {
						innerText: '#uploading%',
						values: {
							uploading: '.'.repeat(((performance.now() - start) / 500) % 4),
						}
					},
				});
			}, 100) as unknown as number;
		} else {
			updateElement(this.#htmlUploadButtonLabel, {
				i18n: '#upload',
			});
		}
	}
		*/

	async #upload(): Promise<void> {
		if (!this.#uploadReady) {
			return;
		}

		this.#setUploadStage('uploading');
		this.#setUploading(true);
		const { response } = await fetchApi<JSONObject>(WORKSHOP_URL, 'upload-item', 1, {
			publishedfileid: this.#selectedItem!.publishedfileid,
			style: this.#selectedStyle!,
			file: await fileToBase64(this.#selectedFile!),
			filename: this.#selectedFile!.name,
			title: this.#htmlStyleTitle!.value ?? this.#selectedItem!.title,
		});
		this.#setUploading(false);
		this.#setUploadReady(false);

		if (response.success) {
			this.#setUploadStage('success');
			await this.#updateMyItems();
		} else {
			this.#setUploadStage('failure');
		}

		/*

		if (response.success) {
			this.#items = (response.result!.items as JSONObject[] | undefined) ?? [];
			this.#uploadedItems = (response.result!.uploaded as JSONObject[] | undefined) ?? [];
			this.#setStage('logged');
		} else {
			this.#items = [];
			this.#uploadedItems = [];
			this.#setStage('unlogged');
		}
		*/
	}

	async #previewClass(usedBy: string, path: string, item: Tf2ItemTemplate): Promise<void> {
		const tf2Class = Tf2CharacterToClass[usedBy];
		if (tf2Class === undefined) {
			console.warn('can\'t find class', usedBy);
			return;
		}

		const character = await Tf2CharacterManager.selectCharacter(tf2Class, loadoutScene, 0);

		await character.removeAllItems();
		await character.toggleItem(item);

		/*
		const model = await Source1ModelManager.createInstance('upload', path, true);
		console.info(model);
		if (model) {
			loadoutScene.addChild(model);
		}
		*/

	}


	/*
	async #prepareFiles2(files: FileList | undefined | null): Promise<void> {
		if (!files || this.#stage !== 'uploading') {
			return;
		}
		console.info(files);

		this.#htmlFilesDescriptors?.replaceChildren();

		for (const file of files) {
			console.info(file)
			const zipRepo = new ZipRepository('upload', file);
			const textResponse = await zipRepo.getFileAsText('manifest.txt');

			if (textResponse.error) {
				continue;
			}

			const repo = new PathPrefixRepository('upload', zipRepo, 'game')

			Repositories.addRepository(repo);

			console.info(textResponse);

			const root = new KvReader().readText(textResponse.text!);
			console.info(root);
			if (!root) {
				continue;
			}
			const modelPlayer = root.getValue('importsession.itemschema.model_player') as string | undefined;
			const modelPlayerPerClass = root.getValue('importsession.itemschema.model_player_per_class') as string | undefined;
			console.info(modelPlayer, modelPlayerPerClass);
			if (!modelPlayer) {
				continue;
			}



			const model = await Source1ModelManager.createInstance('upload', modelPlayer, true);
			console.info(model);
			if (model) {
				loadoutScene.addChild(model);
			}
		}
	}
	*/

	get htmlElement() {
		this.#initHTML();
		return this.#shadowRoot?.host as HTMLElement;
	}
}

function createItem(item: JSONObject, parent: HTMLElement, click?: HarmonyEventListener): void {
	createElement('div', {
		parent,
		class: 'item',
		childs: [
			createElement('img', {
				src: WORKSHOP_UGC_IMG_PREFIX + item.preview_url,
			}),
			createElement('span', {
				innerText: item.title as string,
			}),
		],
		$click: click as (event: PointerEvent) => void,
	});
}

function createStyle(style: number | null, title: string | null, parent: HTMLElement, click?: HarmonyEventListener): void {
	createElement('div', {
		parent,
		class: 'style',
		childs: [
			style !== null && createElement('div', {
				class: 'update',
				childs: [
					createElement('div', {
						innerText: title as string,
					}),
					createElement('div', {
						i18n: {
							innerText: '#update_style_#',
							values: {
								style,
							},
						},
					}),
				],
			}),
			style === null && createElement('span', {
				class: 'create',
				i18n: '#add_a_new_style',
			}),
		],
		$click: click as (event: PointerEvent) => void,
	});
}
