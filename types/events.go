package types

type Event string

const (
	EventButtonNone            Event = "none"
	EventButtonPress           Event = "press"
	EventButtonDoublePress     Event = "double_press"
	EventButtonTriplePress     Event = "triple_press"
	EventButtonLongPress       Event = "long_press"
	EventButtonLongDoublePress Event = "long_double_press"
	EventButtonLongTriplePress Event = "long_triple_press"
	EventButtonHoldPress       Event = "hold_press"
	EventDimmerNone            Event = "none"
	EventDimmerRotateLeft      Event = "rotate_left"
	EventDimmerRotateRight     Event = "rotate_right"
)
