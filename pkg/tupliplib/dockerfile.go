package tupliplib

import (
	"regexp"
	"strings"
	"unicode"
)

// variablePattern matches a variable at the start of the text, i.e., $name, ${name}, or ${name} with a modifier.
// The modifiers - and + have a word that is used if the variable has no value, or if it has one.
var variablePattern = regexp.MustCompile(`^\$(?:([A-Za-z_][A-Za-z0-9_]*)|\{([A-Za-z_][A-Za-z0-9_]*)(?:(:?[-+])([^{}]*))?\})`)

// resolveArguments replaces the variables in the ARG and FROM instructions of a Dockerfile by their values and removes
// the quotes, as Docker does. Every resulting ARG instruction declares a single argument with a value.
// If overrideVersion is non-empty, it is the value of all VERSION arguments.
func resolveArguments(lines []string, overrideVersion string) []string {
	result := make([]string, 0, len(lines))
	// FROM instructions can only use the arguments in front of the first one. All others belong to their build stage.
	global := make(map[string]string)
	scope := global
	for _, line := range lines {
		if instruction, ok := strings.CutPrefix(line, DockerFromInstruction); ok {
			words := splitWords(instruction)
			for i, word := range words {
				words[i] = expand(word, global)
			}
			result = append(result, DockerFromInstruction+Space+strings.Join(words, Space))
			scope = make(map[string]string)
			continue
		}
		instruction, ok := strings.CutPrefix(line, DockerArgInstruction+Space)
		if !ok {
			result = append(result, line)
			continue
		}
		for _, word := range splitWords(instruction) {
			name, value, assigned := strings.Cut(expand(word, scope), ArgEquation)
			if name == VersionArg && overrideVersion != "" {
				value, assigned = overrideVersion, true
			} else if !assigned {
				// A build stage redeclares an argument without a value to use the global one.
				value, assigned = global[name]
			}
			if assigned {
				scope[name] = value
				result = append(result, DockerArgInstruction+Space+name+ArgEquation+value)
			}
		}
	}
	return result
}

// splitWords splits the text at the spaces outside of quotes. The quotes remain.
func splitWords(text string) []string {
	var quote rune
	return strings.FieldsFunc(text, func(char rune) bool {
		switch {
		case quote != 0:
			if char == quote {
				quote = 0
			}
		case char == '"' || char == '\'':
			quote = char
		default:
			return unicode.IsSpace(char)
		}
		return false
	})
}

// expand replaces the variables in the word by their values and removes the quotes.
// Single quotes prevent the replacement. Variables without a value stay as they are, so that errors can name them.
func expand(word string, values map[string]string) string {
	var result strings.Builder
	var quote byte
	for i := 0; i < len(word); i++ {
		char := word[i]
		switch {
		case char == quote:
			quote = 0
		case quote == 0 && (char == '"' || char == '\''):
			quote = char
		case char == '$' && quote != '\'':
			groups := variablePattern.FindStringSubmatch(word[i:])
			if groups == nil {
				result.WriteByte(char)
				continue
			}
			result.WriteString(resolve(groups, values))
			i += len(groups[0]) - 1
		default:
			result.WriteByte(char)
		}
	}
	return result.String()
}

// resolve determines the value of a variable from the groups of the variablePattern.
func resolve(groups []string, values map[string]string) string {
	variable, name, modifier, word := groups[0], groups[1]+groups[2], groups[3], groups[4]
	value, ok := values[name]
	// With a colon, an empty value counts as none.
	hasValue := ok && (value != "" || !strings.HasPrefix(modifier, ":"))
	switch strings.TrimPrefix(modifier, ":") {
	case "-":
		if !hasValue {
			return expand(word, values)
		}
	case "+":
		if !hasValue {
			return ""
		}
		return expand(word, values)
	}
	if !ok {
		return variable
	}
	return value
}
