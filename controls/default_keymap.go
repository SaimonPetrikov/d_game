package controls

import "d_game/core/input"

var DefaultKeymap = input.Keymap{
	ActionMoveRight: {
		input.KeyRight,        // Кнопка [>] на клавиатуре
		input.KeyD,            // Кнопка [D] на клавиатуре
		input.KeyGamepadRight, // Кнопка [>] на крестовине контроллера
	},
	ActionMoveDown: {
		input.KeyDown,
		input.KeyS,
		input.KeyGamepadDown,
	},
	ActionMoveLeft: {
		input.KeyLeft,
		input.KeyA,
		input.KeyGamepadLeft,
	},
	ActionMoveUp: {
		input.KeyUp,
		input.KeyW,
		input.KeyGamepadUp,
	},
	ActionShoot: {
		input.KeyMouseLeft,
		input.KeyGamepadX,
	},
	ActionWeapon1: {
		input.Key1,
	},
	ActionWeapon2: {
		input.Key2,
	},

	ActionConfirm: {
		input.KeyEnter,
		input.KeyGamepadStart,
	},
	ActionRestart: {
		input.KeyR,
		input.KeyGamepadBack,
	},
	ActionDebugAlarm: {
		input.KeyT,
	},
}
