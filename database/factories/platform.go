package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Campaign = factory.New(func(fake *factory.Faker) models.Campaign {
	return models.Campaign{Title: "Kampanye musik", BrandName: "Studio Contoh", Category: "Musik", Platform: "tiktok", Brief: "Buat konten orisinal dengan disclosure iklan dan gunakan materi yang diberikan.", CPM: 5000, Budget: 500000, MinViews: 1000, MaxPerVideo: 250000, Status: "draft", EndDate: fake.Now().AddDate(0, 1, 0).Format("2006-01-02")}
})
var Evidence = factory.New(func(fake *factory.Faker) models.Evidence {
	return models.Evidence{Path: "evidence/test.png", Name: "test.png"}
})
var Account = factory.New(func(fake *factory.Faker) models.SocialAccount {
	return models.SocialAccount{Platform: "tiktok", Handle: "kreator", ProfileURL: "https://www.tiktok.com/@kreator", Status: "verified"}
})
var Submission = factory.New(func(fake *factory.Faker) models.Submission {
	return models.Submission{PostURL: "https://www.tiktok.com/@kreator/video/1234567890"}
})
var Claim = factory.New(func(fake *factory.Faker) models.Claim { return models.Claim{TotalViews: 20000, Status: "pending"} })
var Deposit = factory.New(func(fake *factory.Faker) models.Deposit { return models.Deposit{Amount: 1000000, Status: "pending"} })
var Withdrawal = factory.New(func(fake *factory.Faker) models.Withdrawal {
	return models.Withdrawal{Amount: 50000, Status: "pending"}
})
var Membership = factory.New(func(fake *factory.Faker) models.Membership { return models.Membership{} })
var BankSetting = factory.New(func(fake *factory.Faker) models.BankSetting {
	return models.BankSetting{Key: "bank", BankName: "Bank Demo", AccountNumber: "0000000000", AccountHolder: "DEMO - BUKAN REKENING TRANSFER"}
})
var LedgerEntry = factory.New(func(fake *factory.Faker) models.LedgerEntry {
	return models.LedgerEntry{Reference: fake.Unique().Email(), Description: "Test entry"}
})
var AuditLog = factory.New(func(fake *factory.Faker) models.AuditLog { return models.AuditLog{Action: "test", Details: "test"} })
