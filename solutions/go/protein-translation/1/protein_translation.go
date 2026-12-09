package proteintranslation

import (
	"errors"
)

type Nucleotide struct {
	Aminoacid string
	Codon     string
}

var ErrStop = errors.New("Stop")
var ErrInvalidBase = errors.New("Base")

func FromRNA(rna string) ([]string, error) {

	decodedRna := make([]string, 0)
	for index := 0; index < len(rna); index += 3 {

		codonFromRna := ""
		if index+3 > len(rna) {
			codonFromRna = rna[index:]
		} else {
			codonFromRna = rna[index : index+3]
		}
		codon, err := FromCodon(codonFromRna)
		if errors.Is(err, ErrStop) {
			break
		}

		if errors.Is(err, ErrInvalidBase) {
			return make([]string, 0), ErrInvalidBase
		}

		decodedRna = append(decodedRna, codon)
	}

	return decodedRna, nil
}

func FromCodon(codon string) (string, error) {
	var nucleotides = buildNeuclotides()

	for _, v := range nucleotides {
		if v.Codon == codon {
			if v.Aminoacid == "STOP" {
				return "", ErrStop
			}
			return v.Aminoacid, nil
		}
	}
	return "", ErrInvalidBase
}

func buildNeuclotides() []Nucleotide {
	nucleotides := make([]Nucleotide, 17)

	nucleotides[0] = Nucleotide{Aminoacid: "Methionine", Codon: "AUG"}
	nucleotides[1] = Nucleotide{Aminoacid: "Phenylalanine", Codon: "UUU"}
	nucleotides[2] = Nucleotide{Aminoacid: "Phenylalanine", Codon: "UUC"}
	nucleotides[3] = Nucleotide{Aminoacid: "Leucine", Codon: "UUA"}
	nucleotides[4] = Nucleotide{Aminoacid: "Leucine", Codon: "UUG"}
	nucleotides[5] = Nucleotide{Aminoacid: "Serine", Codon: "UCU"}
	nucleotides[6] = Nucleotide{Aminoacid: "Serine", Codon: "UCC"}
	nucleotides[7] = Nucleotide{Aminoacid: "Serine", Codon: "UCA"}
	nucleotides[8] = Nucleotide{Aminoacid: "Serine", Codon: "UCG"}
	nucleotides[9] = Nucleotide{Aminoacid: "Tyrosine", Codon: "UAU"}
	nucleotides[10] = Nucleotide{Aminoacid: "Tyrosine", Codon: "UAC"}
	nucleotides[11] = Nucleotide{Aminoacid: "Cysteine", Codon: "UGU"}
	nucleotides[12] = Nucleotide{Aminoacid: "Cysteine", Codon: "UGC"}
	nucleotides[13] = Nucleotide{Aminoacid: "Tryptophan", Codon: "UGG"}
	nucleotides[14] = Nucleotide{Aminoacid: "STOP", Codon: "UAA"}
	nucleotides[15] = Nucleotide{Aminoacid: "STOP", Codon: "UAG"}
	nucleotides[16] = Nucleotide{Aminoacid: "STOP", Codon: "UGA"}

	return nucleotides
}
