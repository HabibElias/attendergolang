package main

import (
	"flag"
	"log"
	"time"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/database"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/valueobjects"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func main() {
	clear := flag.Bool("clear", false, "wipe all seeded domain tables before exiting")
	flag.Parse()

	config.InitConfig()
	database.Connect(config.CFG)
	database.Migrate()
	security.InitPasswordUtils(config.CFG)

	if *clear {
		clearAll(database.DB)
		log.Println("Cleared database records.")
		return
	}

	seedDemoData(database.DB)
	log.Println("Seeded Attender demo workspace (teacher@attender.com / TeacherPass123!, student@attender.com / StudentPass123!, admin@attender.com + security@attender.com / Gatekeeper#2026!).")
}

func clearAll(db *gorm.DB) {
	models := []interface{}{
		&entities.CampusEvent{},
		&entities.CourseJoinRequest{},
		&entities.ExcuseRequest{},
		&entities.AttendanceRecord{},
		&entities.AttendanceSession{},
		&entities.Enrollment{},
		&entities.ClassSchedule{},
		&entities.Classroom{},
		&entities.Session{},
		&entities.VerificationToken{},
		&entities.MFABackupCode{},
		&entities.RoleChangeRequest{},
		&entities.AccessReview{},
		&entities.SecurityAlert{},
		&entities.User{},
	}
	for _, m := range models {
		if err := db.Unscoped().Where("1 = 1").Delete(m).Error; err != nil {
			log.Fatalf("failed clearing table: %v", err)
		}
	}
}

func seedDemoData(db *gorm.DB) {
	teacherHash, err := security.PWD.HashPassword("TeacherPass123!")
	if err != nil {
		log.Fatalf("hash error: %v", err)
	}
	studentHash, err := security.PWD.HashPassword("StudentPass123!")
	if err != nil {
		log.Fatalf("hash error: %v", err)
	}

	teacher := entities.User{
		ID:              uuid.MustParse("11111111-1111-4111-8111-111111111111"),
		Email:           "teacher@attender.com",
		PasswordHash:    teacherHash,
		FullName:        "Prof. Eleanor Vance",
		Role:            valueobjects.RoleTeacher,
		Department:      "Computer Science",
		Code:            "FAC-0204",
		PhotoURL:        "/images/avatars/prof-eleanor.jpg",
		ProfileComplete: true,
	}
	teacherTwo := entities.User{
		ID:              uuid.MustParse("11111111-1111-4111-8111-111111111222"),
		Email:           "samuel@attender.com",
		PasswordHash:    teacherHash,
		FullName:        "Dr. Samuel Bekele",
		Role:            valueobjects.RoleTeacher,
		Department:      "Computer Science",
		Code:            "FAC-0311",
		ProfileComplete: true,
	}
	david := entities.User{
		ID:              uuid.MustParse("22222222-2222-4222-8222-222222222222"),
		Email:           "student@attender.com",
		PasswordHash:    studentHash,
		FullName:        "David Miller",
		Role:            valueobjects.RoleStudent,
		Department:      "B.Sc. Computer Science",
		Code:            "STU-1042",
		PhotoURL:        "/images/avatars/student-david.jpg",
		ProfileComplete: true,
	}

	extraStudents := []entities.User{
		{ID: uuid.MustParse("33333333-3333-4333-8333-333333333001"), Email: "hanna.t@university.edu", PasswordHash: studentHash, FullName: "Hanna Tesfaye", Role: valueobjects.RoleStudent, Department: "B.Sc. Computer Science", Code: "STU-1001", ProfileComplete: true},
		{ID: uuid.MustParse("33333333-3333-4333-8333-333333333002"), Email: "abel.g@university.edu", PasswordHash: studentHash, FullName: "Abel Girma", Role: valueobjects.RoleStudent, Department: "B.Sc. Computer Science", Code: "STU-1008", ProfileComplete: true},
		{ID: uuid.MustParse("33333333-3333-4333-8333-333333333003"), Email: "selam.b@university.edu", PasswordHash: studentHash, FullName: "Selam Bekele", Role: valueobjects.RoleStudent, Department: "B.Sc. Computer Science", Code: "STU-1014", ProfileComplete: true},
		{ID: uuid.MustParse("33333333-3333-4333-8333-333333333004"), Email: "yonas.a@university.edu", PasswordHash: studentHash, FullName: "Yonas Alemu", Role: valueobjects.RoleStudent, Department: "B.Sc. Computer Science", Code: "STU-1019", ProfileComplete: true},
		{ID: uuid.MustParse("33333333-3333-4333-8333-333333333005"), Email: "liya.m@university.edu", PasswordHash: studentHash, FullName: "Liya Mekonnen", Role: valueobjects.RoleStudent, Department: "B.Sc. Computer Science", Code: "STU-1027", ProfileComplete: true},
		{ID: uuid.MustParse("33333333-3333-4333-8333-333333333006"), Email: "nahom.t@university.edu", PasswordHash: studentHash, FullName: "Nahom Tadesse", Role: valueobjects.RoleStudent, Department: "B.Sc. Computer Science", Code: "STU-1033", ProfileComplete: true},
	}

	db.FirstOrCreate(&teacher, "email = ?", teacher.Email)
	db.FirstOrCreate(&teacherTwo, "email = ?", teacherTwo.Email)
	db.FirstOrCreate(&david, "email = ?", david.Email)
	for i := range extraStudents {
		db.FirstOrCreate(&extraStudents[i], "email = ?", extraStudents[i].Email)
	}

	seedAltSection(db, teacherTwo)
	seedAdmins(db)
	defer markSeedVerified(db)

	var count int64
	db.Model(&entities.Classroom{}).Where("teacher_id = ?", teacher.ID).Count(&count)
	if count > 0 {
		return
	}

	courses := []entities.Classroom{
		{
			TeacherID: teacher.ID, Code: "CS 301", Name: "Software Engineering", Room: "Room 204", InstructorName: teacher.FullName, Icon: "book",
			Schedules: []entities.ClassSchedule{
				{Day: "Monday", StartTime: "09:00", EndTime: "10:30"},
				{Day: "Wednesday", StartTime: "09:00", EndTime: "10:30"},
			},
		},
		{
			TeacherID: teacher.ID, Code: "CS 310", Name: "Database Systems", Room: "Lab 112", InstructorName: teacher.FullName, Icon: "layers",
			Schedules: []entities.ClassSchedule{
				{Day: "Tuesday", StartTime: "11:00", EndTime: "12:30"},
			},
		},
		{
			TeacherID: teacher.ID, Code: "CS 204", Name: "Data Structures & Algorithms", Room: "Hall B3", InstructorName: teacher.FullName, Icon: "bolt",
			Schedules: []entities.ClassSchedule{
				{Day: "Thursday", StartTime: "14:00", EndTime: "15:30"},
			},
		},
	}
	for i := range courses {
		db.Create(&courses[i])
	}

	pendingApplicant := entities.User{
		ID:              uuid.MustParse("33333333-3333-4333-8333-333333333099"),
		Email:           "meron.s@university.edu",
		PasswordHash:    studentHash,
		FullName:        "Meron Solomon",
		Role:            valueobjects.RoleStudent,
		Department:      "B.Sc. Computer Science",
		Code:            "STU-1099",
		ProfileComplete: true,
	}
	db.FirstOrCreate(&pendingApplicant, "email = ?", pendingApplicant.Email)
	db.Create(&entities.CourseJoinRequest{
		ClassID:   courses[0].ID,
		StudentID: pendingApplicant.ID,
		Note:      "Transferring into Section A morning schedule.",
		Status:    valueobjects.ExcuseStatusPending,
	})

	allStudents := append([]entities.User{david}, extraStudents...)
	for _, st := range allStudents {
		for i := range courses {
			db.Create(&entities.Enrollment{ClassID: courses[i].ID, StudentID: st.ID, StudentCode: st.Code})
		}
	}

	now := time.Now()
	pastOneStart := now.AddDate(0, 0, -5).Add(-90 * time.Minute)
	pastOneEnd := now.AddDate(0, 0, -5)
	pastOne := entities.AttendanceSession{
		ClassID: courses[1].ID, SessionDate: pastOneStart.Format("2006-01-02"), AttendanceCode: "482915",
		IsActive: false, StartedAt: pastOneStart, EndedAt: &pastOneEnd, CodeExpiresAt: pastOneEnd,
		RotationSeconds: 60, LateAfterMinutes: 10, EnforceGeofence: true, GeofenceRadiusMeters: 50,
	}
	db.Create(&pastOne)

	pastTwoStart := now.AddDate(0, 0, -2).Add(-90 * time.Minute)
	pastTwoEnd := now.AddDate(0, 0, -2)
	pastTwo := entities.AttendanceSession{
		ClassID: courses[2].ID, SessionDate: pastTwoStart.Format("2006-01-02"), AttendanceCode: "519044",
		IsActive: false, StartedAt: pastTwoStart, EndedAt: &pastTwoEnd, CodeExpiresAt: pastTwoEnd,
		RotationSeconds: 60, LateAfterMinutes: 10, EnforceGeofence: true, GeofenceRadiusMeters: 50,
	}
	db.Create(&pastTwo)

	for idx, st := range allStudents {
		stStatus1 := valueobjects.StatusPresent
		stStatus2 := valueobjects.StatusPresent
		if idx == 3 || idx == 4 { // Selam / Yonas / Liya realistic risk variation
			stStatus1 = valueobjects.StatusLate
		}
		if idx == 4 || idx == 5 { // Yonas & Liya missed recent session
			stStatus2 = valueobjects.StatusAbsent
		}
		t1 := pastOneStart.Add(3 * time.Minute)
		db.Create(&entities.AttendanceRecord{
			SessionID: pastOne.ID, ClassID: courses[1].ID, StudentID: st.ID,
			Status: stStatus1, Channel: valueobjects.ChannelQR, DistanceMeters: 12, CheckedInAt: &t1,
		})
		var checked2 *time.Time
		if stStatus2 != valueobjects.StatusAbsent {
			t2 := pastTwoStart.Add(4 * time.Minute)
			checked2 = &t2
		}
		db.Create(&entities.AttendanceRecord{
			SessionID: pastTwo.ID, ClassID: courses[2].ID, StudentID: st.ID,
			Status: stStatus2, Channel: valueobjects.ChannelCode, DistanceMeters: 18, CheckedInAt: checked2,
		})
	}

	liveSess := entities.AttendanceSession{
		ClassID:              courses[0].ID,
		SessionDate:          now.Format("2006-01-02"),
		AttendanceCode:       "739204",
		IsActive:             true,
		StartedAt:            now,
		CodeExpiresAt:        now.Add(60 * time.Second),
		RotationSeconds:      60,
		LateAfterMinutes:     10,
		EnforceGeofence:      true,
		GeofenceRadiusMeters: 50,
	}
	db.Create(&liveSess)

	for i, st := range extraStudents[:3] {
		status := valueobjects.StatusPresent
		if i == 2 {
			status = valueobjects.StatusLate
		}
		tLive := now.Add(time.Duration(i+1) * time.Minute)
		db.Create(&entities.AttendanceRecord{
			SessionID: liveSess.ID, ClassID: courses[0].ID, StudentID: st.ID,
			Status: status, Channel: valueobjects.ChannelQR, DistanceMeters: 14, CheckedInAt: &tLive,
		})
	}

	db.Create(&entities.ExcuseRequest{
		ClassID: courses[0].ID, StudentID: extraStudents[3].ID, SessionDate: pastTwoStart.Format("2006-01-02"),
		Category: valueobjects.ExcuseCategoryMedical, Reason: "Dental surgery follow-up with campus clinic note attached.", Status: valueobjects.ExcuseStatusPending,
	})
	db.Create(&entities.ExcuseRequest{
		ClassID: courses[1].ID, StudentID: david.ID, SessionDate: pastTwoStart.Format("2006-01-02"),
		Category: valueobjects.ExcuseCategoryAcademic, Reason: "Representing computer science society at inter-university symposium.", Status: valueobjects.ExcuseStatusPending,
	})

	db.Create(&entities.CampusEvent{
		Date:       now.AddDate(0, 0, 3).Format("2006-01-02"),
		CourseCode: "Campus",
		CourseName: "Faculty Research Symposium (No Classes)",
		Room:       "Main Auditorium",
		TimeRange:  "All Day",
		Kind:       "holiday",
	})
}

// seedAltSection runs on every seed so databases created before the second
// instructor existed still get the duplicate CS 301 section.
func seedAltSection(db *gorm.DB, teacherTwo entities.User) {
	altSection := entities.Classroom{
		TeacherID:      teacherTwo.ID,
		Code:           "CS 301",
		Name:           "Software Engineering (Sec B)",
		Room:           "Lab 108",
		InstructorName: teacherTwo.FullName,
		Icon:           "book",
		Schedules: []entities.ClassSchedule{
			{Day: "Tuesday", StartTime: "11:00", EndTime: "12:30"},
			{Day: "Thursday", StartTime: "11:00", EndTime: "12:30"},
		},
	}
	db.Where("teacher_id = ? AND code = ?", altSection.TeacherID, altSection.Code).
		FirstOrCreate(&altSection)
}

// seedAdmins creates two security administrators so role changes can always
// be approved by someone other than the requester (separation of duties).
// Both must enroll MFA at first sign-in before admin tools unlock.
func seedAdmins(db *gorm.DB) {
	hash, err := security.PWD.HashPassword("Gatekeeper#2026!")
	if err != nil {
		log.Fatalf("hash error: %v", err)
	}
	admins := []entities.User{
		{ID: uuid.MustParse("44444444-4444-4444-8444-444444444001"), Email: "admin@attender.com", PasswordHash: hash, FullName: "Meseret Alemu", Role: valueobjects.RoleAdmin, Department: "IT Security Office", Code: "ADM-0001", ProfileComplete: true},
		{ID: uuid.MustParse("44444444-4444-4444-8444-444444444002"), Email: "security@attender.com", PasswordHash: hash, FullName: "Dawit Haile", Role: valueobjects.RoleAdmin, Department: "IT Security Office", Code: "ADM-0002", ProfileComplete: true},
	}
	for i := range admins {
		db.FirstOrCreate(&admins[i], "email = ?", admins[i].Email)
	}
}

// markSeedVerified activates seeded demo accounts (they skip email verification).
func markSeedVerified(db *gorm.DB) {
	now := time.Now()
	db.Model(&entities.User{}).
		Where("(email LIKE ? OR email LIKE ?) AND email_verified_at IS NULL", "%@attender.com", "%@university.edu").
		Updates(map[string]interface{}{"email_verified_at": &now, "password_changed_at": &now})
}
