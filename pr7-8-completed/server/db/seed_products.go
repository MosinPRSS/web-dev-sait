package db

import (
	"log"
	"os"
	"path/filepath"

	"web_dev/models"
	"web_dev/modules/media"

	"gorm.io/gorm"
)

// productImage - имя и публичный путь фото товара
const (
	productImageName    = "pila.png"
	productImagePath    = "/media/products/pila.png"
	defaultDeliveryInfo = "Доставим завтра"
)

// attrSeed - характеристика товара
type attrSeed struct {
	Name  string
	Value string
}

// productSeed - данные о товаре
type productSeed struct {
	CategorySlug string
	Name         string
	Slug         string
	Description  string
	Brand        string
	Price        float64
	Unit         string
	Stock        int
	Attrs        []attrSeed
}

// defaultProducts - initial catalog products: 3 products per category with one common photo
var defaultProducts = []productSeed{
	{
		CategorySlug: "stroymaterialy",
		Name:         "Цемент ЦЕМ II 42,5Н М500, 50 кг",
		Slug:         "cement-m500-50kg",
		Description:  "Портландцемент со шлаком для фундаментов и кладочных растворов. Быстрый набор прочности, морозостойкость.",
		Brand:        "Цементный двор",
		Price:        349,
		Unit:         "уп.",
		Stock:        120,
		Attrs: []attrSeed{
			{Name: "Марка", Value: "М500"},
			{Name: "Вес", Value: "50 кг"},
			{Name: "Морозостойкость", Value: "F200"},
		},
	},
	{
		CategorySlug: "stroymaterialy",
		Name:         "Кирпич керамический одинарный М150",
		Slug:         "kirpich-keramicheskiy-m150",
		Description:  "Керамический рядовой кирпич для кладки стен и цоколей. Гладкая поверхность, коричнево-красный цвет.",
		Brand:        "Стройкерамика",
		Price:        18.50,
		Unit:         "шт.",
		Stock:        12000,
		Attrs: []attrSeed{
			{Name: "Прочность", Value: "М150"},
			{Name: "Морозостойкость", Value: "F50"},
			{Name: "Вес", Value: "3,5 кг"},
		},
	},
	{
		CategorySlug: "stroymaterialy",
		Name:         "Гипсокартонный лист Knauf, 2500×1200×12,5 мм",
		Slug:         "gipsokarton-knauf-2500x1200",
		Description:  "ГКЛ для обшивки стен и потолков внутри помещений. Улучшенная кромка, круговая.",
		Brand:        "Knauf",
		Price:        559,
		Unit:         "шт.",
		Stock:        45,
		Attrs: []attrSeed{
			{Name: "Толщина", Value: "12,5 мм"},
			{Name: "Размер", Value: "2500×1200 мм"},
			{Name: "Вес", Value: "9,5 кг"},
		},
	},
	{
		CategorySlug: "otdelochnye-materialy",
		Name:         "Шпаклёвка финишная Vetonit LR+, 20 кг",
		Slug:         "shpaklevka-vetonit-lr-20kg",
		Description:  "Финишная шпаклёвка на полимерном вяжущем под покраску и оклейку обоями.",
		Brand:        "Vetonit",
		Price:        899,
		Unit:         "уп.",
		Stock:        60,
		Attrs: []attrSeed{
			{Name: "Расход", Value: "1,2 кг/м²"},
			{Name: "Вес", Value: "20 кг"},
			{Name: "Время высыхания", Value: "24 часа"},
		},
	},
	{
		CategorySlug: "otdelochnye-materialy",
		Name:         "Краска интерьерная Dulux EasyCare, белая, 10 л",
		Slug:         "kraska-dulux-easycare-10l",
		Description:  "Моющаяся матовая краска для стен и потолков. Устойчива к мытью без потери декоративности.",
		Brand:        "Dulux",
		Price:        3499,
		Unit:         "шт.",
		Stock:        32,
		Attrs: []attrSeed{
			{Name: "Объём", Value: "10 л"},
			{Name: "Цвет", Value: "белый"},
			{Name: "Степень блеска", Value: "матовая"},
		},
	},
	{
		CategorySlug: "otdelochnye-materialy",
		Name:         "Обои флизелиновые под покраску, 1,06×10 м",
		Slug:         "oboi-flizelinovye-1-06x10",
		Description:  "Флизелиновые обои с текстурной поверхностью под последующую окраску в 2 слоя.",
		Brand:        "Flizer",
		Price:        1299,
		Unit:         "рул.",
		Stock:        40,
		Attrs: []attrSeed{
			{Name: "Ширина рулона", Value: "1,06 м"},
			{Name: "Длина рулона", Value: "10 м"},
			{Name: "Основа", Value: "флизелин"},
		},
	},
	{
		CategorySlug: "okna-i-dveri",
		Name:         "Дверь межкомнатная экошпон «Белёный дуб», 800×2000 мм",
		Slug:         "dver-mezhkomnatnaya-belyy-dub-800x2000",
		Description:  "Глухая межкомнатная дверь с покрытием экошпон. Толщина полотна 35 мм, совместима с любой фурнитурой.",
		Brand:        "Дверной контур",
		Price:        4990,
		Unit:         "шт.",
		Stock:        15,
		Attrs: []attrSeed{
			{Name: "Размеры", Value: "800×2000 мм"},
			{Name: "Покрытие", Value: "экошпон"},
		},
	},
	{
		CategorySlug: "okna-i-dveri",
		Name:         "Окно ПВХ Rehau Blitz, 1400×1300 мм",
		Slug:         "okno-pvh-rehau-blitz-1400x1300",
		Description:  "Двухкамерный пластиковый стеклопакет. Профиль 70 мм с U-образным армированием.",
		Brand:        "Rehau",
		Price:        12500,
		Unit:         "шт.",
		Stock:        8,
		Attrs: []attrSeed{
			{Name: "Ширина профиля", Value: "70 мм"},
			{Name: "Камеры", Value: "5"},
			{Name: "Камер в стеклопакете", Value: "2"},
		},
	},
	{
		CategorySlug: "instrumenty",
		Name:         "Пила циркулярная сетевая Stavr ПДЭ-235/2100",
		Slug:         "pila-cirkulyarnaya-stavr-pde-235-2100",
		Description:  "Сетевая дисковая пила с плавным пуском и глубиной пропила до 85 мм при 90°.",
		Brand:        "Stavr",
		Price:        6199,
		Unit:         "шт.",
		Stock:        12,
		Attrs: []attrSeed{
			{Name: "Мощность", Value: "2100 Вт"},
			{Name: "Диаметр диска", Value: "235 мм"},
			{Name: "Посадочный диаметр", Value: "30 мм"},
			{Name: "Число оборотов", Value: "4500 об/мин"},
			{Name: "Глубина пропила (90°)", Value: "85 мм"},
			{Name: "Глубина пропила (45°)", Value: "65 мм"},
			{Name: "Плавный пуск", Value: "есть"},
			{Name: "Вес", Value: "7,8 кг"},
		},
	},
	{
		CategorySlug: "instrumenty",
		Name:         "Шуруповёрт-перфоратор Bosch UniversalImpact 18V, 1×2,0 А·ч",
		Slug:         "shurupovyort-bosch-universalimpact-18v",
		Description:  "Аккумуляторная ударная дрель-шуруповёрт с 20 ступенями момента и встроенной подсветкой.",
		Brand:        "Bosch",
		Price:        12990,
		Unit:         "шт.",
		Stock:        20,
		Attrs: []attrSeed{
			{Name: "Макс. крутящий момент", Value: "40 Н·м"},
			{Name: "Напряжение аккумулятора", Value: "18 В"},
			{Name: "Ёмкость аккумулятора", Value: "2,0 А·ч"},
			{Name: "Число оборотов", Value: "0-1400 об/мин"},
		},
	},
	{
		CategorySlug: "instrumenty",
		Name:         "Перфоратор SDS-plus Makita HR2470, 780 Вт",
		Slug:         "perforator-makita-hr2470-780wt",
		Description:  "Профессиональный перфоратор для монтажа и сверления. Крепление SDS-plus, энергия удара 2,7 Дж.",
		Brand:        "Makita",
		Price:        11990,
		Unit:         "шт.",
		Stock:        18,
		Attrs: []attrSeed{
			{Name: "Мощность", Value: "780 Вт"},
			{Name: "Крепление", Value: "SDS-plus"},
			{Name: "Энергия удара", Value: "2,7 Дж"},
		},
	},
	{
		CategorySlug: "santehnika",
		Name:         "Смеситель для мойки Grohe Eurosmart, хром",
		Slug:         "smesitel-moyki-grohe-eurosmart",
		Description:  "Однорычажный смеситель из латунного сплава. Керамический картридж 28 мм, совместим с любым водонагревателем.",
		Brand:        "Grohe",
		Price:        7990,
		Unit:         "шт.",
		Stock:        25,
		Attrs: []attrSeed{
			{Name: "Тип", Value: "однорычажный"},
			{Name: "Материал", Value: "латунь"},
			{Name: "Аэратор", Value: "для экономии воды"},
		},
	},
	{
		CategorySlug: "santehnika",
		Name:         "Унитаз-компакт напольный Sanita Luxe, белый",
		Slug:         "unitaz-sanita-luxe",
		Description:  "Напольный унитаз с бачком и двухрежимным сливом. Крепёж в комплекте.",
		Brand:        "Sanita",
		Price:        9990,
		Unit:         "шт.",
		Stock:        10,
		Attrs: []attrSeed{
			{Name: "Способ установки", Value: "напольный"},
			{Name: "Слив", Value: "двухрежимный"},
		},
	},
	{
		CategorySlug: "santehnika",
		Name:         "Труба полипропиленовая PN20, 25 мм, 1 м",
		Slug:         "truba-pp-pn20-25mm",
		Description:  "Труба для холодного и горячего водоснабжения. Монтаж сваркой встык через фитинги.",
		Brand:        "Record",
		Price:        89,
		Unit:         "м.",
		Stock:        500,
		Attrs: []attrSeed{
			{Name: "Наружный диаметр", Value: "25 мм"},
			{Name: "Класс давления", Value: "PN20"},
			{Name: "Материал", Value: "PP-R"},
		},
	},
}

// seedProducts - catalog products for all categories with one common photo
func seedProducts(db *gorm.DB) {
	log.Printf("SEEDING PRODUCTS...")

	// фото товара: содержимое вшито в бинарник (go:embed), выгружаем в media, если ещё нет
	productsDir := media.Subdir(media.DirProducts)
	publicImageFilepath := filepath.Join(productsDir, productImageName)
	if _, err := os.Stat(publicImageFilepath); os.IsNotExist(err) {
		if err := os.WriteFile(publicImageFilepath, media.ProductImageRaw, 0o644); err != nil {
			log.Printf("Failed to store product image: %v", err)
			return
		}
	}

	// размеры фото - из заголовка файла
	imageBytes, err := os.ReadFile(publicImageFilepath)
	if err != nil {
		log.Printf("Failed to read product image: %v", err)
		return
	}
	imageConfig, err := media.DecodeImage(imageBytes)
	if err != nil {
		log.Printf("Failed to decode product image: %v", err)
		return
	}

	for _, seed := range defaultProducts {
		var count int64
		db.Model(&models.Product{}).Where("slug = ?", seed.Slug).Count(&count)
		if count > 0 {
			continue
		}

		var category models.Category
		err := db.Where("slug = ?", seed.CategorySlug).First(&category).Error
		if err != nil {
			log.Printf("Skipping product %q: category %q not found", seed.Name, seed.CategorySlug)
			continue
		}

		attrs := make([]models.Attr, 0, len(seed.Attrs))
		for _, a := range seed.Attrs {
			attrs = append(attrs, models.Attr{Name: a.Name, Value: a.Value})
		}

		product := models.Product{
			Name:         seed.Name,
			Slug:         seed.Slug,
			Description:  seed.Description,
			Price:        seed.Price,
			Unit:         seed.Unit,
			Brand:        seed.Brand,
			InStock:      seed.Stock > 0,
			Stock:        seed.Stock,
			DeliveryInfo: defaultDeliveryInfo,
			CategoryID:   &category.ID,
			Attrs:        attrs,
			Images: []models.ProductImage{{
				Image: models.Image{
					Filename: productImageName,
					Filepath: productImagePath,
					Width:    imageConfig.Width,
					Height:   imageConfig.Height,
				},
				IsPrimary: true,
			}},
		}

		if err := db.Create(&product).Error; err != nil {
			log.Printf("Failed to seed product %q: %v", seed.Name, err)
		} else {
			log.Printf("Product seeded: %s", seed.Name)
		}
	}
}
