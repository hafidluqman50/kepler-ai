package model

func ValidUUID(text string) bool {
    if len(text) != 36 {
        return false
    }

    for position, character := range text {
        switch position {
        case 8, 13, 18, 23:
            if character != '-' {
                return false
            }
        default:
            if !(character >= '0' && character <= '9' || character >= 'a' && character <= 'f' || character >= 'A' && character <= 'F') {
                return false
            }
        }
    }

    return true
}
