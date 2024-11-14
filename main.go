package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// Entry point: validates input arguments and initiates file processing. // Точка входа: проверяет входные аргументы и инициирует обработку файла.
func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: program <input_file> <output_file>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content := readFile(inputFile)

    // Apply all transformations to the input content // Примените все преобразования к входному содержимому 
	modifiedContent := applyTransformations(string(content))
	writeFile(outputFile, modifiedContent)
	fmt.Println("File processed successfully.")
}

// Reads content from a file and returns it as a string // Считывает содержимое из файла и возвращает его в виде строки
func readFile(filename string) string {
    words, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error reading file:")
		log.Fatal(err)
    }
	return string(words)
}

// Writes content to the specified output file // Запись содержимого в указанный файл вывода
func writeFile(filename string, content string) {
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		fmt.Println("Error writing file:")
		log.Fatal(err)
	}
}

// Applies a series of transformations on the input text: // Применяет ряд преобразований к вводимому тексту:
// 1. Converts case based on specific keywords. // 1. Преобразует регистр на основе определенных ключевых слов.
// 2. Replaces 'a' with 'an' if the following word starts with a vowel or 'h'. // 2. Заменяет 'a' на 'an', если следующее слово начинается с гласной или 'h'.
// 3. Corrects punctuation spacing and single-quote placement. // 3. Корректирует расстановку знаков препинания и одиночных кавычек.
func applyTransformations(input string) string {
	finalResult := ""
	modifiedwords := createSlice(input) 
	modifiedwords = applyCaseTransformations(modifiedwords) 
	modifiedwords = replaceAWithAn(modifiedwords) 
	finalResult = correctPunctuation(modifiedwords) 
	finalResult = correctQuotes(finalResult) 
	return finalResult
}

// Tokenizes the input text into words and punctuation marks, ensuring // Токенизирует входной текст на слова и знаки препинания, гарантируя,
// that punctuation marks are treated as separate tokens. // что знаки препинания будут рассматриваться как отдельные лексемы
func createSlice(input string) []string {
	words := strings.Fields(input)
	var result []string
	var str1 string // temporary string

	for _, word := range words {
		for _, char := range word {
            if char == '(' && str1 != "" {
				result = append(result, str1)
				str1 = "("
				continue
			}

			if char == ')' && str1 != "" {
				str1 = str1 + ")"
				result = append(result, str1)
				str1 = ""
				continue
			}

			if isPunctuation(char) {
                if str1 != "" {
					result = append(result, str1)
					str1 = ""
				}
                result = append(result, string(char))
			} else {
                str1 += string(char)
			}
		}
        if str1 != "" {
			result = append(result, str1)
			str1 = ""
		}
    }

	return result
}

// Helper function to check if a character is a punctuation mark // Вспомогательная функция для проверки того, является ли символ знаком препинания
func isPunctuation(r rune) bool {
	return r == '.' || r == ',' || r == '!' || r == '?' || r == ';' || r == ':'
}

// Applies specific transformations based on keywords such as (up), (low), (cap), // Применяет определенные преобразования на основе ключевых слов, таких как (up), (low), (cap),
// converting hex and binary values to decimal when detected. // преобразуя шестнадцатеричные и двоичные значения в десятичные при обнаружении.
func applyCaseTransformations(words []string) []string {
    for i := 0; i < len(words); i++ {
		switch words[i] {
		case "(hex)":
			decimal, _ := strconv.ParseInt(words[i-1], 16, 64)
			words[i-1] = strconv.FormatInt(decimal, 10)
			words = append(words[:i], words[i+1:]...)

		case "(bin)":
			decimal, _ := strconv.ParseInt(words[i-1], 2, 64)
			words[i-1] = strconv.FormatInt(decimal, 10)
			words = append(words[:i], words[i+1:]...)

		case "(up)":
			words[i-1] = ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)

		case "(low)":
			words[i-1] = ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)

		case "(cap)":
			words[i-1] = Capitalize(words[i-1])
			words = append(words[:i], words[i+1:]...)

        // Process multi-word transformations such as "(up, <number>)", "(low, <number>)", etc. // Обрабатывайте многословные преобразования, такие как «(вверх, <число>)», «(вниз, <число>)» и т.д.
		case "(up", "(low", "(cap":

			z := words[i+2]
			z = z[:len(z)-1] // cuting closing bracket: 5) -> 5, 
			numberOfWords, _ := strconv.Atoi(z) // converting string into int
			words = append(words[:i+1], words[i+3:]...) // cuting out part of instruction: ",5)"

			for j := 1; j <= numberOfWords; j++ {
				if i-j >= 0 {
					switch words[i] {
					case "(up":
						words[i-j] = ToUpper(words[i-j])
					case "(low":
						words[i-j] = ToLower(words[i-j])
					case "(cap":
						words[i-j] = Capitalize(words[i-j])
                    }
				} else {
					fmt.Println("Specified number of words in instruction is too long: ", words[i], ",", z)
					break
				}
			}
			words = append(words[:i], words[i+1:]...)
		}
	}
	return words
}

// Adjusts "a" to "an" if the following word starts with a vowel or 'h' // Превращает «a» в «an», если следующее слово начинается с гласной или «h».
func replaceAWithAn(words []string) []string {
	for i := 0; i < len(words)-1; i++ {
		// Check if the current word is "a" or "A"
		// Проверьте, является ли текущее слово «a» или «A»
		if words[i] == "a" || words[i] == "A" {
			nextWord := words[i+1]
			if len(nextWord) > 0 {
				// Check if the first stracter of the next word is a vowel or 'h'
				// Проверьте, является ли первый символ следующего слова гласным или 'h'.
				firstChar := nextWord[0]
				if strings.ContainsAny("aeiouhAEIOUH", string(firstChar)) {
					// Replace with "an" or "An" based on original capitalization
					// Заменить на «an» или «An» в соответствии с оригинальной капитализацией
					if words[i] == "A" {
						words[i] = "An"
					} else {
						words[i] = "an"
					}
				}
			}
		}
	}
	return words
}

// Ensures punctuation marks are attached to the preceding word // Обеспечивает прикрепление знаков препинания к предыдущему слову
// with a space following the punctuation (except grouped punctuation like "!?"). // с пробелом после знака препинания (за исключением сгруппированных знаков препинания, таких как «!?»).
func correctPunctuation(words []string) string {
	var result string
	for _, str := range words {
		if isPunctuation(rune(str[0])) {
			result = result[:len(result)-1]
		}
		result = result + str + " "
	}
	return result
}

// Adjusts the placement of single quotes in the text, removing unnecessary spaces // Корректирует размещение одинарных кавычек в тексте, удаляя лишние пробелы
func correctQuotes(text string) string {
	result := ""
	inQuote := false
	for i := 0; i < len(text); i++ {
		char := text[i]
		if char == '\'' {
			if !inQuote {
				if len(result) > 0 && text[i+1] == ' ' {
					i++
				}
				inQuote = true
			} else {
				inQuote = false
				result += string(char)
				continue
			}
		} else if char == ' ' && inQuote && i+1 < len(text) && text[i+1] == '\'' {
			continue
		}
		result += string(char)
	}
	return result
}

// Преобразование строки в верхний регистр
// Helper functions from existing repository
func ToUpper(s string) string {
	return strings.ToUpper(s)
}

// Преобразование строки в нижний регистр
func ToLower(s string) string {
	return strings.ToLower(s)
}

// Преобразование строки в заглавную версию
func Capitalize(s string) string {
	result := strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
	return result
}
