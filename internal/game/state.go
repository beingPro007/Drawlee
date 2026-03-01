package game

type GamePhase string

const (
	PhaseWaiting  GamePhase = "waiting"
	PhaseStarting GamePhase = "starting"
	PhasePickWord GamePhase = "pick_word"
	PhaseDrawing  GamePhase = "drawing"
	PhaseRoundEnd GamePhase = "round_end"
	PhaseGameOver GamePhase = "game_over"
)

type MessageType string

const (
	MsgPlayerJoin    MessageType = "player_join"
	MsgPlayerLeave   MessageType = "player_leave"
	MsgDraw          MessageType = "draw"
	MsgGuess         MessageType = "guess"
	MsgGameState     MessageType = "game_state"
	MsgRoundStart    MessageType = "round_start"
	MsgRoundEnd      MessageType = "round_end"
	MsgGameOver      MessageType = "game_over"
	MsgWordChoices   MessageType = "word_choices"
	MsgWordChosen    MessageType = "word_chosen"
	MsgCorrectGuess  MessageType = "correct_guess"
	MsgChat          MessageType = "chat"
	MsgError         MessageType = "error"
	MsgTimerUpdate   MessageType = "timer_update"
)