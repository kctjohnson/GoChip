package compiler

import (
	"fmt"

	"github.com/kctjohnson/chip8-emu/internal/chip8/parser"
)

type InstructionFormat int

const (
	CMD InstructionFormat = iota
	CMD_VAL
	CMD_REG
	CMD_REG_VAL
	CMD_REG_REG
	CMD_REG_SPC
	CMD_SPC_REG
	CMD_SPC_VAL
	CMD_REG_REG_VAL
)

type Instruction struct {
	Format InstructionFormat
	Tokens []parser.Token
	Offset int
}

type InstructionSet struct {
	Instructions []Instruction
}

func NewInstructionSet(tokens []parser.Token) (*InstructionSet, error) {
	is := &InstructionSet{}
	if err := is.parse(tokens); err != nil {
		return nil, err
	}
	return is, nil
}

func (is *InstructionSet) parse(tokens []parser.Token) error {
	curOffset := 0x200
	labels := map[string]int{}
	is.Instructions = []Instruction{}

	for i := 0; i < len(tokens); i++ {
		curToken := tokens[i]
		switch curToken.Type {
		case parser.ILLEGAL:
			fmt.Printf("Illegal token found! %#v\n", curToken)
			return nil
		case parser.EOF:
			is.sanitizeLabels(labels)
			return nil
		case parser.UNKNOWNIDENT:
			fmt.Printf("Unknown identifier found! %#v\n", curToken)
			return nil
		case parser.LABEL_DEF:
			labels[curToken.Literal] = curOffset
			i++
		case parser.CLS:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD,
				Tokens: []parser.Token{curToken},
				Offset: curOffset,
			})
			curOffset += 0x2
		case parser.SYSCALL:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_VAL,
				Tokens: tokens[i : i+2],
				Offset: curOffset,
			})
			curOffset += 0x2
			i++
		case parser.CALL:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_VAL,
				Tokens: tokens[i : i+2],
				Offset: curOffset,
			})
			curOffset += 0x2
			i++
		case parser.RET:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD,
				Tokens: []parser.Token{curToken},
				Offset: curOffset,
			})
			curOffset += 0x2
		case parser.JMP:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_VAL,
				Tokens: tokens[i : i+2],
				Offset: curOffset,
			})
			curOffset += 0x2
			i++
		case parser.RJMP:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_VAL,
				Tokens: tokens[i : i+2],
				Offset: curOffset,
			})
			curOffset += 0x2
			i++
		case parser.SEQ:
			if tokens[i+6].Type == parser.REG {
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_REG_REG,
					Tokens: tokens[i : i+10],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 9
			} else {
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_REG_VAL,
					Tokens: tokens[i : i+7],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 6
			}
		case parser.SNEQ:
			if tokens[i+6].Type == parser.REG {
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_REG_REG,
					Tokens: tokens[i : i+10],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 9
			} else {
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_REG_VAL,
					Tokens: tokens[i : i+7],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 6
			}
		case parser.JKP:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.JKNP:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.WK:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.MOV:
			switch tokens[i+1].Type {
			case parser.REG:
				if tokens[i+6].Type == parser.REG {
					is.Instructions = append(is.Instructions, Instruction{
						Format: CMD_REG_REG,
						Tokens: tokens[i : i+10],
						Offset: curOffset,
					})
					curOffset += 0x2
					i += 9
				} else if tokens[i+6].Type == parser.DELAY {
					is.Instructions = append(is.Instructions, Instruction{
						Format: CMD_REG_SPC,
						Tokens: tokens[i : i+7],
					})
					i += 6
				} else {
					is.Instructions = append(is.Instructions, Instruction{
						Format: CMD_REG_VAL,
						Tokens: tokens[i : i+7],
						Offset: curOffset,
					})
					curOffset += 0x2
					i += 6
				}
			case parser.I:
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_SPC_VAL,
					Tokens: tokens[i : i+4],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 3
			case parser.DELAY:
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_SPC_REG,
					Tokens: tokens[i : i+7],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 6
			case parser.SND_DELAY:
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_SPC_REG,
					Tokens: tokens[i : i+7],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 6
			}
		case parser.ADD:
			switch tokens[i+1].Type {
			case parser.REG:
				switch tokens[i+6].Type {
				case parser.REG:
					is.Instructions = append(is.Instructions, Instruction{
						Format: CMD_REG_REG,
						Tokens: tokens[i : i+10],
						Offset: curOffset,
					})
					curOffset += 0x2
					i += 9
				default:
					is.Instructions = append(is.Instructions, Instruction{
						Format: CMD_REG_VAL,
						Tokens: tokens[i : i+7],
						Offset: curOffset,
					})
					curOffset += 0x2
					i += 6
				}
			case parser.I:
				is.Instructions = append(is.Instructions, Instruction{
					Format: CMD_SPC_REG,
					Tokens: tokens[i : i+7],
					Offset: curOffset,
				})
				curOffset += 0x2
				i += 6
			}
		case parser.SUB:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG_REG,
				Tokens: tokens[i : i+10],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 9
		case parser.OR:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG_REG,
				Tokens: tokens[i : i+10],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 9
		case parser.AND:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG_REG,
				Tokens: tokens[i : i+10],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 9
		case parser.XOR:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG_REG,
				Tokens: tokens[i : i+10],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 9
		case parser.SHR:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.SHL:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.BRND:
			if len(tokens)-i < 7 || tokens[i+1].Type != parser.REG ||
				tokens[i+2].Type != parser.LBRACKET || tokens[i+4].Type != parser.RBRACKET ||
				tokens[i+5].Type != parser.COMMA {
				return fmt.Errorf("BRND requires a register and a byte mask (BRND REG[0], 0xFF)")
			}
			register, mask := valueToInt(tokens[i+3]), valueToInt(tokens[i+6])
			if register < 0 || register > 0xF {
				return fmt.Errorf("BRND register %q must be in the range 0 to 15", tokens[i+3].Literal)
			}
			if mask < 0 || mask > 0xFF {
				return fmt.Errorf("BRND mask %q must be in the range 0 to 255", tokens[i+6].Literal)
			}
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG_VAL,
				Tokens: tokens[i : i+7],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 6
		case parser.DRW:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG_REG_VAL,
				Tokens: tokens[i : i+12],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 9
		case parser.FX29:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.FX33:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
			i += 4
		case parser.FX55:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
		case parser.FX65:
			is.Instructions = append(is.Instructions, Instruction{
				Format: CMD_REG,
				Tokens: tokens[i : i+5],
				Offset: curOffset,
			})
			curOffset += 0x2
		}
	}
	return nil
}

// Goes through and updates any tokens that have label references
func (is *InstructionSet) sanitizeLabels(labels map[string]int) {
	for i, inst := range is.Instructions {
		for j, tok := range inst.Tokens {
			if tok.Type == parser.LABEL_REF {
				labelOffset := fmt.Sprintf("%d", labels[inst.Tokens[j].Literal])
				is.Instructions[i].Tokens[j].Type = parser.DECIMAL
				is.Instructions[i].Tokens[j].Literal = labelOffset
			}
		}
	}
}
