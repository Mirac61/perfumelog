package perfume

import (
	"slices"
	"strings"
)

type noteImage struct {
	slug    string
	aliases []string
}

// noteImages names the notes that can have a photo, in German and English.
var baseNoteImages = []noteImage{
	// Zitrus und Frucht
	{"bergamot", []string{"Bergamotte", "Bergamot", "Calabrian Bergamot", "Italian Bergamot", "Kalabrische Bergamotte"}},
	{"lemon", []string{"Zitrone", "Lemon", "Amalfi Lemon", "Sicilian Lemon", "Italian Lemon", "Sizilianische Zitrone"}},
	{"lime", []string{"Limette", "Lime"}},
	{"orange", []string{"Orange", "Sweet Orange", "Blood Orange", "Blutorange"}},
	{"bitter-orange", []string{"Bitterorange", "Bitter Orange", "Bigarade"}},
	{"mandarin", []string{"Mandarine", "Mandarin", "Mandarin Orange", "Green Mandarin", "Red Mandarin", "Italian Mandarin"}},
	{"grapefruit", []string{"Grapefruit"}},
	{"yuzu", []string{"Yuzu"}},
	{"apple", []string{"Apfel", "Apple", "Green Apple", "Red Apple", "Grüner Apfel"}},
	{"pineapple", []string{"Ananas", "Pineapple"}},
	{"pear", []string{"Birne", "Pear"}},
	{"peach", []string{"Pfirsich", "Peach"}},
	{"plum", []string{"Pflaume", "Plum"}},
	{"raspberry", []string{"Himbeere", "Raspberry"}},
	{"blackcurrant", []string{"Schwarze Johannisbeere", "Cassis", "Blackcurrant", "Black Currant"}},
	{"coconut", []string{"Kokos", "Kokosnuss", "Coconut"}},
	{"fig", []string{"Feige", "Fig"}},
	{"cherry", []string{"Kirsche", "Cherry", "Sour Cherry", "Sauerkirsche", "Black Cherry", "Schwarzkirsche", "Schwarze Kirsche", "Amarena Cherry", "Amarenakirsche"}},
	{"date", []string{"Dattel", "Dates"}},
	// Blumen
	{"rose", []string{"Rose", "Damask Rose", "Bulgarian Rose", "Turkish Rose", "May Rose", "Damaszener Rose", "Bulgarische Rose"}},
	{"jasmine", []string{"Jasmin", "Jasmine", "Jasmine Sambac", "Egyptian Jasmine", "Grandiflorum Jasmine", "Jasmin Sambac"}},
	{"lavender", []string{"Lavendel", "Lavender", "French Lavender", "Lavandin"}},
	{"violet", []string{"Veilchen", "Violet"}},
	{"iris", []string{"Iris", "Schwertlilie", "Orris", "Orris Root", "Iriswurzel"}},
	{"geranium", []string{"Geranie", "Pelargonie", "Geranium", "Bourbon Geranium"}},
	{"orange-blossom", []string{"Orangenblüte", "Orange Blossom"}},
	{"neroli", []string{"Neroli"}},
	{"ylang-ylang", []string{"Ylang-Ylang", "Ylang Ylang"}},
	{"tuberose", []string{"Tuberose"}},
	{"lily-of-the-valley", []string{"Maiglöckchen", "Lily of the Valley"}},
	{"peony", []string{"Pfingstrose", "Peony"}},
	{"magnolia", []string{"Magnolie", "Magnolia"}},
	// Grün und Kräuter
	{"sage", []string{"Salbei", "Sage", "Clary Sage", "Muskatellersalbei"}},
	{"rosemary", []string{"Rosmarin", "Rosemary"}},
	{"mint", []string{"Minze", "Mint", "Peppermint", "Spearmint", "Pfefferminze"}},
	{"basil", []string{"Basilikum", "Basil"}},
	{"thyme", []string{"Thymian", "Thyme"}},
	{"green-tea", []string{"Grüner Tee", "Green Tea", "Matcha"}},
	{"tobacco", []string{"Tabak", "Tobacco", "Tobacco Leaf", "Tabakblatt"}},
	{"violet-leaf", []string{"Veilchenblatt", "Violet Leaf"}},
	{"juniper", []string{"Wacholder", "Juniper", "Juniper Berries", "Wacholderbeeren"}},
	// Gewürze
	{"black-pepper", []string{"Pfeffer", "Schwarzer Pfeffer", "Pepper", "Black Pepper"}},
	{"pink-pepper", []string{"Rosa Pfeffer", "Pink Pepper"}},
	{"cardamom", []string{"Kardamom", "Cardamom"}},
	{"cinnamon", []string{"Zimt", "Cinnamon", "Ceylon Cinnamon"}},
	{"clove", []string{"Nelke", "Gewürznelke", "Clove", "Cloves"}},
	{"nutmeg", []string{"Muskat", "Muskatnuss", "Nutmeg"}},
	{"ginger", []string{"Ingwer", "Ginger"}},
	{"saffron", []string{"Safran", "Saffron"}},
	{"anise", []string{"Anis", "Sternanis", "Anise", "Star Anise"}},
	// Holz und Harz
	{"cedar", []string{"Zeder", "Zedernholz", "Cedar", "Cedarwood", "Virginia Cedar", "Atlas Cedar", "Texas Cedar", "Virginiazeder", "Atlaszeder"}},
	{"sandalwood", []string{"Sandelholz", "Sandalwood", "Australian Sandalwood", "Mysore Sandalwood"}},
	{"oud", []string{"Oud", "Adlerholz", "Agarholz", "Agarholz (Oud)", "Agarwood", "Agarwood (Oud)"}},
	{"vetiver", []string{"Vetiver", "Haitian Vetiver", "Bourbon Vetiver", "Java Vetiver"}},
	{"patchouli", []string{"Patschuli", "Patchouli", "Indonesian Patchouli"}},
	{"guaiac-wood", []string{"Guajakholz", "Guaiac Wood"}},
	{"palo-santo", []string{"Palo Santo"}},
	{"oakmoss", []string{"Eichenmoos", "Oakmoss"}},
	{"birch", []string{"Birke", "Birch", "Birch Tar", "Birkenteer"}},
	{"pine", []string{"Kiefer", "Pine"}},
	{"incense", []string{"Weihrauch", "Incense", "Frankincense", "Olibanum"}},
	{"myrrh", []string{"Myrrhe", "Myrrh"}},
	{"benzoin", []string{"Benzoe", "Benzoin", "Siam Benzoin"}},
	{"labdanum", []string{"Labdanum", "Cistus", "Zistrose"}},
	// Süß und Übriges
	{"vanilla", []string{"Vanille", "Vanilla", "Bourbon Vanilla", "Madagascar Vanilla", "Vanilla Absolute", "Bourbon-Vanille", "Madagaskar-Vanille"}},
	{"tonka", []string{"Tonka", "Tonkabohne", "Tonka Bean"}},
	{"caramel", []string{"Karamell", "Caramel"}},
	{"chocolate", []string{"Schokolade", "Chocolate", "Dark Chocolate"}},
	{"cacao", []string{"Kakao", "Cacao", "Cocoa", "Cacao Pod"}},
	{"coffee", []string{"Kaffee", "Coffee", "Espresso"}},
	{"honey", []string{"Honig", "Honey"}},
	{"almond", []string{"Mandel", "Almond", "Bitter Almond", "Bittermandel"}},
	{"praline", []string{"Praline"}},
	{"rum", []string{"Rum"}},
	{"leather", []string{"Leder", "Leather", "Suede", "Wildleder"}},
	{"amber", []string{"Amber"}},
	{"musk", []string{"Moschus", "Musk", "White Musk", "Weißer Moschus", "Clean Musk"}},
	{"ambergris", []string{"Ambra", "Ambergris"}},
	{"sea-salt", []string{"Meersalz", "Sea Salt"}},
}

var noteImages = slices.Concat(baseNoteImages, additionalNoteImages)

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

// NoteKey gives aliases one identity and keeps unknown names comparable.
func NoteKey(name string) string {
	if slug, known := NoteImageSlug(name); known {
		return "slug:" + slug
	}
	return "name:" + normalizeNoteName(name)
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
