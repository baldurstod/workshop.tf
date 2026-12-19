import { Tf2ItemManager } from 'loadout';
import { PRODUCTION } from './bundleoptions';

export const HTML_NAMESPACE_URI = 'http://www.w3.org/1999/xhtml';

export const CHARACTERS_SKINS = ['red', 'blue'];
export const MAX_UNUSUAL_EFFECTS_PER_CHARACTER = 5;

export const startAnim = 'stand_secondary';
export const baseClassTexturePath = './css/img/class/';
export const baseAnimDataPath = './json/animations/';
export const TF2_COMPETITIVE_STAGE = 'models/props_ui/competitive_stage';
export const TF2_CASUAL_BADGE = 'models/vgui/12v12_badge';
export const TF2_TOOLBOX_MODEL = 'models/weapons/w_models/w_toolbox';
export const RECORDER_DEFAULT_FILENAME = 'Loadout.tf recording.webm';
export const STEAM_PROFILE_URL = 'https://steamcommunity.com/profiles/';
export const STEAM_DEFAULT_PROFILE_URL = STEAM_PROFILE_URL + '76561197960265728';
export const TF2_GROUP_URL = 'https://steamcommunity.com/groups/tf2loadout/discussions/1';

export const TF2_REPOSITORY = 'https://tf2content.loadout.tf/';
export const inventoryPath = TF2_REPOSITORY + 'materials/';
export const UNUSUALS_IMAGES_DIR = './img/unusuals/';

export const SFM_DEFAULT_ANIMATION_GROUPS_URL = './json/sfm_defaultanimationgroups.json';
export const LOADOUT_DISPOSITIONS_URL = './json/characters_positions.json';

export const SHADERTOY_VIEW_URL = 'https://www.shadertoy.com/view/';

export const TF2_MAP_LIST_URL = 'https://tf2content.loadout.tf/maps_manifest.json';

export const MEDIC_RELEASE_DOVE_COUNT = 10;
export const TF2_DOVE_MODEL = 'models/props_forest/dove';
export const ENTITY_FLYING_BIRD_SPEED_MIN = 200;
export const ENTITY_FLYING_BIRD_SPEED_MAX = 500;

export const ACCURATE_SKINS_EXTENSION_LINK = 'https://accurateskins.com/';

export const TF2_WARPAINT_DEFINITIONS_URL = TF2_REPOSITORY + 'generated/warpaint_definitions.json';
export const TF2_WARPAINT_PICTURES_URL = TF2_REPOSITORY + 'generated/warpaint_pictures.json';
export const TF2_WARPAINT_ENGLISH_URL = TF2_REPOSITORY + 'generated/items/tf_proto_obj_defs_english.json';
export const STEAM_ECONOMY_IMAGE_PREFIX = 'https://steamcommunity-a.akamaihd.net/economy/image/';

export const SHARE_LOADOUT_URL = 'https://share.loadout.tf/';

export const WORKSHOP_UGC_URL = 'https://ugc.workshop.tf/';
export const WORKSHOP_UGC_IMG_PREFIX = 'https://images.steamusercontent.com/ugc/';
export const WORKSHOP_REPO = 'workshop_';

export const ACE_EDITOR_URI = 'https://cdnjs.cloudflare.com/ajax/libs/ace/1.4.12/ace.js';

export const LOADOUT_LAYOUT = 'loadout';
export const COMPARE_WARPAINTS_LAYOUT = 'compare warpaints';

export const LOW_QUALITY_TEXTURE_SIZE = 256;
export const MID_QUALITY_TEXTURE_SIZE = 512;

export const MAIN_CANVAS = 'main_canvas';

export const WORKSHOP_URL = PRODUCTION ? 'https://workshop.tf/' : 'https://workshop.localhost:17870/';
Tf2ItemManager.workshopUrl = WORKSHOP_URL;
