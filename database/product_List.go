package database

var productList []Product

type Product struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	ImageUrl    string `json:"imageUrl"`
}

func Store(p Product) Product {
	p.ID = len(productList) + 1
	productList = append(productList, p)
	return p
}

func List() []Product {
	return productList
}

func Get(productID int) *Product {
	for _, product := range productList {
		if product.ID == productID {
			return &product
		}
	}
	return nil
}

func Update(product Product) {
	for idx, p := range productList {
		if p.ID == product.ID {
			productList[idx] = product
		}
	}
}

func Delete(productID int) {
	var tempList []Product

	for _, p := range productList {
		if p.ID != productID {
			tempList = append(tempList, p)
		}
	}
	productList = tempList
}

func init() {

	prd1 := Product{
		ID:          1,
		Title:       "Orenge",
		Description: "I love Orenge ",
		Price:       100,
		ImageUrl:    "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcT4gaWeYoNcOKG7wAzGiVm1IYHnZ23VInerFg&s",
	}
	prd2 := Product{
		ID:          2,
		Title:       "Apple",
		Description: "I love Apple ",
		Price:       146,
		ImageUrl:    "https://img.lb.wbmdstatic.com/vim/live/webmd/consumer_assets/site_images/articles/health_tools/healing_foods_slideshow/1800ss_getty_rf_apples.jpg?resize=750px:*&output-quality=75",
	}
	prd3 := Product{
		ID:          3,
		Title:       "Banana",
		Description: "I love banana ",
		Price:       200,
		ImageUrl:    "https://www.bobtailfruit.co.uk/media/mageplaza/blog/post/4/2/42e9as7nataai4a6jcufwg.jpeg",
	}
	prd4 := Product{
		ID:          4,
		Title:       "grip",
		Description: "Grip is not bad ",
		Price:       280,
		ImageUrl:    "https://www.shutterstock.com/image-photo/wine-grape-anggur-red-globe-600nw-2158227127.jpg",
	}

	productList = append(productList, prd1, prd2, prd3, prd4)

}
