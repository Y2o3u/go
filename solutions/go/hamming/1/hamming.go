package hamming
import 	"errors"

func Distance(a, b string) (int, error) {
	
	//panic("Implement the Distance function")

	dis := 0 
	var err error
	if len(a) == len(b){
		for  i := 0; i < len(a) ; i++ {
		if a[i] != b[i] {
			dis++
			}
		}	
	}else {
		err = errors.New("strings must be same length")
	}
	return dis, err
	
}
