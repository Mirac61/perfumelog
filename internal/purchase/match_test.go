package purchase

import "testing"

func TestExactMatch(t *testing.T) {
	tests := []struct {
		name  string
		query string
		brand string
		hit   string
		want  bool
	}{
		{name: "same name", query: "Bleu de Chanel", hit: "Bleu de Chanel", brand: "Chanel", want: true},
		{name: "brand and name", query: "Chanel  Bleu de Chanel", hit: "Bleu de Chanel", brand: "Chanel", want: true},
		{name: "name and brand", query: "Bleu de Chanel Chanel", hit: "Bleu de Chanel", brand: "Chanel", want: true},
		{name: "case and whitespace", query: "  BLEU DE chanel ", hit: "Bleu de Chanel", brand: "Chanel", want: true},
		{name: "similar name is not exact", query: "Bleu", hit: "Bleu de Chanel", brand: "Chanel"},
		{name: "another brand is not exact", query: "Chanel Bleu de Chanel", hit: "Bleu de Chanel", brand: "Dior"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ExactMatch(test.query, test.hit, test.brand); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
