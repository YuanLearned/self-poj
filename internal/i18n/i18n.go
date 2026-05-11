package i18n

type Language string

const (
	ZhCN Language = "zh-CN"
	EnUS Language = "en-US"
)

type Messages map[string]map[Language]string

var DefaultMessages = Messages{
	"success": {
		ZhCN: "操作成功",
		EnUS: "Success",
	},
}

var messages Messages

func Init(msgs Messages) {
	messages = make(Messages)
	for key, langMap := range DefaultMessages {
		messages[key] = langMap
	}
	for key, langMap := range msgs {
		if messages[key] == nil {
			messages[key] = make(map[Language]string)
		}
		for lang, msg := range langMap {
			messages[key][lang] = msg
		}
	}
}

func Get(key string, lang Language) string {
	if messages == nil {
		return key
	}
	if langMap, ok := messages[key]; ok {
		if msg, ok := langMap[lang]; ok {
			return msg
		}
		if msg, ok := langMap[EnUS]; ok {
			return msg
		}
	}
	return key
}

func SetMessage(key string, lang Language, message string) {
	if messages == nil {
		messages = make(Messages)
	}
	if messages[key] == nil {
		messages[key] = make(map[Language]string)
	}
	messages[key][lang] = message
}
