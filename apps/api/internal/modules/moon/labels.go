package moon

func PhaseNameTh(phase string) string {
	switch phase {
	case "new_moon":
		return "จันทร์ดับ"
	case "waxing_crescent":
		return "ข้างขึ้นเสี้ยว"
	case "first_quarter":
		return "ครึ่งดวงข้างขึ้น"
	case "waxing_gibbous":
		return "ข้างขึ้นเกือบเต็มดวง"
	case "full_moon":
		return "จันทร์เพ็ญ"
	case "waning_gibbous":
		return "ข้างแรมเกือบเต็มดวง"
	case "last_quarter":
		return "ครึ่งดวงข้างแรม"
	default:
		return "ข้างแรมเสี้ยว"
	}
}

func PhaseNameEn(phase string) string {
	switch phase {
	case "new_moon":
		return "New Moon"
	case "waxing_crescent":
		return "Waxing Crescent"
	case "first_quarter":
		return "First Quarter"
	case "waxing_gibbous":
		return "Waxing Gibbous"
	case "full_moon":
		return "Full Moon"
	case "waning_gibbous":
		return "Waning Gibbous"
	case "last_quarter":
		return "Last Quarter"
	default:
		return "Waning Crescent"
	}
}

func BuildThaiInterpretation(phase string) string {
	switch phase {
	case "new_moon":
		return "วันนี้เหมาะกับการพักใจและตั้งเจตนาเล็ก ๆ ให้ตัวเอง ลองเลือกสิ่งหนึ่งที่อยากเริ่มใหม่โดยไม่ต้องกดดันผลลัพธ์"
	case "waxing_crescent":
		return "พลังของข้างขึ้นเสี้ยวชวนให้ค่อย ๆ ขยับไปข้างหน้า เริ่มจากก้าวเล็ก ๆ ที่ทำได้จริง แล้วสังเกตว่ารู้สึกอย่างไร"
	case "first_quarter":
		return "ช่วงครึ่งดวงข้างขึ้นเหมาะกับการตัดสินใจและปรับแผน มองอุปสรรคเป็นข้อมูลเพื่อเลือกทางที่เบาขึ้นสำหรับตัวเอง"
	case "waxing_gibbous":
		return "ข้างขึ้นเกือบเต็มดวงชวนให้ทบทวนรายละเอียดก่อนสิ่งต่าง ๆ จะชัดเจนขึ้น ปรับหนึ่งจุดที่สำคัญโดยไม่ต้องไล่ตามความสมบูรณ์แบบ"
	case "full_moon":
		return "จันทร์เพ็ญเป็นสัญลักษณ์ของความชัดเจนและการปล่อยวาง ลองถามตัวเองว่าอะไรควรเก็บไว้ และอะไรควรวางลงอย่างอ่อนโยน"
	case "waning_gibbous":
		return "ข้างแรมเกือบเต็มดวงเหมาะกับการแบ่งปันและสรุปบทเรียน เลือกสิ่งที่ได้เรียนรู้มาเปลี่ยนเป็นการดูแลตัวเองในวันถัดไป"
	case "last_quarter":
		return "ครึ่งดวงข้างแรมชวนให้จัดลำดับความสำคัญใหม่ ปล่อยงาน ความคาดหวัง หรือความคิดที่กินพื้นที่ใจเกินจำเป็น"
	default:
		return "ข้างแรมเสี้ยวเหมาะกับการพัก ปิดรอบ และเตรียมพื้นที่ให้รอบใหม่ ดูแลพลังของตัวเองอย่างนุ่มนวลและไม่เร่งรีบ"
	}
}
