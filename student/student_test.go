package student

import (
	"testing"

	"github.com/asaskevich/govalidator"
	. "github.com/onsi/gomega"
)

func TestStudentValidator(t *testing.T){
	g := NewGomegaWithT(t)

	t.Run("Should pass with valid data", func(t *testing.T) {
		s := Student{
			Fullname: "John Doe",
			Age: 	20,	
			Email: "john.doe@example.com",
			GPA: 	3.50,
		}
		ok, err := govalidator.ValidateStruct(s)
		g.Expect(ok).To(BeTrue())
		g.Expect(err).To(BeNil())
	})

	t.Run("Should fail when Fullname is empty", func(t *testing.T) {
		s := Student{
			Fullname: "",
			Age: 	20,	
			Email: "john.doe@example.com",
			GPA: 	3.50,
		}
		ok, err := govalidator.ValidateStruct(s)
		g.Expect(ok).To(BeFalse())
		g.Expect(err.Error()).To(Equal("Fullname is required"))
	})

	t.Run("Should fail when Age is less than 18", func(t *testing.T) {
		s := Student{
			Fullname: "John Doe",
			Age: 	17,	
			Email: "john.doe@example.com",
			GPA: 	3.50,
		}
		ok, err := govalidator.ValidateStruct(s)
		g.Expect(ok).To(BeFalse())
		g.Expect(err.Error()).To(Equal("Age must be at least 18"))
	})

	t.Run("Should fail when Email is invalid", func(t *testing.T) {
		s := Student{
			Fullname: "John Doe",
			Age: 	20,	
			Email: "",
			GPA: 	3.50,
		}
		ok, err := govalidator.ValidateStruct(s)
		g.Expect(ok).To(BeFalse())
		g.Expect(err.Error()).To(Equal("Email is required"))
	})

	t.Run("Should fail when GPA is over 4.00", func(t *testing.T) {
		s := Student{
			Fullname: "John Doe",
			Age: 	20,	
			Email: "john.doe@example.com",
			GPA: 	4.50,
		}
		ok, err := govalidator.ValidateStruct(s)
		g.Expect(ok).To(BeFalse())
		g.Expect(err.Error()).To(Equal("GPA must be between 0.00 and 4.00"))
	})
}