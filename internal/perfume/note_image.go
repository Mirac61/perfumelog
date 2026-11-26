package perfume

import "strings"

type noteImage struct {
	slug    string
	aliases []string
}

// noteImages names the notes that can have a photo, in German and English.
var noteImages = []noteImage{
	// Zitrus und Frucht
	{"bergamot", []string{"Bergamotte", "Bergamot"}},
	{"lemon", []string{"Zitrone", "Lemon", "Amalfi Lemon"}},
	{"lime", []string{"Limette", "Lime"}},
	{"orange", []string{"Orange"}},
	{"bitter-orange", []string{"Bitterorange", "Bitter Orange"}},
	{"mandarin", []string{"Mandarine", "Mandarin", "Mandarin Orange"}},
	{"grapefruit", []string{"Grapefruit"}},
	{"yuzu", []string{"Yuzu"}},
	{"apple", []string{"Apfel", "Apple", "Green Apple"}},
	{"pineapple", []string{"Ananas", "Pineapple"}},
	{"pear", []string{"Birne", "Pear"}},
	{"peach", []string{"Pfirsich", "Peach"}},
	{"plum", []string{"Pflaume", "Plum"}},
	{"raspberry", []string{"Himbeere", "Raspberry"}},
	{"blackcurrant", []string{"Schwarze Johannisbeere", "Cassis", "Blackcurrant", "Black Currant"}},
	{"coconut", []string{"Kokos", "Kokosnuss", "Coconut"}},
	{"fig", []string{"Feige", "Fig"}},
	{"cherry", []string{"Kirsche", "Cherry"}},
	{"date", []string{"Dattel", "Dates"}},
	// Blumen
	{"rose", []string{"Rose"}},
	{"jasmine", []string{"Jasmin", "Jasmine"}},
	{"lavender", []string{"Lavendel", "Lavender"}},
	{"violet", []string{"Veilchen", "Violet"}},
	{"iris", []string{"Iris", "Schwertlilie", "Orris"}},
	{"geranium", []string{"Geranie", "Pelargonie", "Geranium"}},
	{"orange-blossom", []string{"Orangenblüte", "Orange Blossom"}},
	{"neroli", []string{"Neroli"}},
	{"ylang-ylang", []string{"Ylang-Ylang", "Ylang Ylang"}},
	{"tuberose", []string{"Tuberose"}},
	{"lily-of-the-valley", []string{"Maiglöckchen", "Lily of the Valley"}},
	{"peony", []string{"Pfingstrose", "Peony"}},
	{"magnolia", []string{"Magnolie", "Magnolia"}},
	// Grün und Kräuter
	{"sage", []string{"Salbei", "Sage", "Clary Sage"}},
	{"rosemary", []string{"Rosmarin", "Rosemary"}},
	{"mint", []string{"Minze", "Mint"}},
	{"basil", []string{"Basilikum", "Basil"}},
	{"thyme", []string{"Thymian", "Thyme"}},
	{"green-tea", []string{"Grüner Tee", "Green Tea"}},
	{"tobacco", []string{"Tabak", "Tobacco", "Tobacco Leaf"}},
	{"violet-leaf", []string{"Veilchenblatt", "Violet Leaf"}},
	{"juniper", []string{"Wacholder", "Juniper Berries"}},
	// Gewürze
	{"black-pepper", []string{"Pfeffer", "Schwarzer Pfeffer", "Pepper", "Black Pepper"}},
	{"pink-pepper", []string{"Rosa Pfeffer", "Pink Pepper"}},
	{"cardamom", []string{"Kardamom", "Cardamom"}},
	{"cinnamon", []string{"Zimt", "Cinnamon"}},
	{"clove", []string{"Nelke", "Gewürznelke", "Clove", "Cloves"}},
	{"nutmeg", []string{"Muskat", "Muskatnuss", "Nutmeg"}},
	{"ginger", []string{"Ingwer", "Ginger"}},
	{"saffron", []string{"Safran", "Saffron"}},
	{"anise", []string{"Anis", "Sternanis", "Star Anise"}},
	// Holz und Harz
	{"cedar", []string{"Zeder", "Zedernholz", "Cedar", "Cedarwood"}},
	{"sandalwood", []string{"Sandelholz", "Sandalwood"}},
	{"oud", []string{"Oud", "Adlerholz", "Agarwood"}},
	{"vetiver", []string{"Vetiver"}},
	{"patchouli", []string{"Patschuli", "Patchouli"}},
	{"guaiac-wood", []string{"Guajakholz", "Guaiac Wood"}},
	{"palo-santo", []string{"Palo Santo"}},
	{"oakmoss", []string{"Eichenmoos", "Oakmoss"}},
	{"birch", []string{"Birke", "Birch"}},
	{"pine", []string{"Kiefer", "Pine"}},
	{"incense", []string{"Weihrauch", "Incense", "Frankincense"}},
	{"myrrh", []string{"Myrrhe", "Myrrh"}},
	{"benzoin", []string{"Benzoe", "Benzoin"}},
	{"labdanum", []string{"Labdanum"}},
	// Süß und Übriges
	{"vanilla", []string{"Vanille", "Vanilla"}},
	{"tonka", []string{"Tonka", "Tonkabohne", "Tonka Bean"}},
	{"caramel", []string{"Karamell", "Caramel"}},
	{"chocolate", []string{"Schokolade", "Chocolate"}},
	{"cacao", []string{"Kakao", "Cacao", "Cocoa"}},
	{"coffee", []string{"Kaffee", "Coffee"}},
	{"honey", []string{"Honig", "Honey"}},
	{"almond", []string{"Mandel", "Almond"}},
	{"praline", []string{"Praline"}},
	{"rum", []string{"Rum"}},
	{"leather", []string{"Leder", "Leather"}},
	{"amber", []string{"Amber"}},
	{"musk", []string{"Moschus", "Musk"}},
	{"ambergris", []string{"Ambra", "Ambergris"}},
	{"sea-salt", []string{"Meersalz", "Sea Salt"}},
}

var noteSlugByName = indexNoteImages()

func indexNoteImages() map[string]string {
	index := map[string]string{}
	for _, image := range noteImages {
		for _, alias := range image.aliases {
			index[normalizeNoteName(alias)] = image.slug
		}
	}
	return index
}

func normalizeNoteName(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(name)), " ")
}

// NoteImageSlug matches whole names only, so "Rosmarin" never gets the picture of a rose.
func NoteImageSlug(name string) (slug string, ok bool) {
	slug, ok = noteSlugByName[normalizeNoteName(name)]
	return slug, ok
}

func NoteImageSlugs() []string {
	var slugs []string
	for _, image := range noteImages {
		slugs = append(slugs, image.slug)
	}
	return slugs
}
