package i18n

func Setup() {
	messages := LoadDefaultMessages()
	Init(messages)
}
