package testdata

// Word lists for generated test data. They were written by hand for this project and are
// released under the project's MIT license; see testdata/NOTICE. City and company names
// are assembled from generic words, so any match with a real place or business is
// coincidence. Changing a list changes generated output, so treat edits as a breaking change.
// data_test.go pins every list to the same records as blood-test-data's testdata/data.blood.

// firstNames lists given names, drawn uniformly.
var firstNames = []string{
	"Aaron", "Abigail", "Adam", "Adrian", "Aiden", "Alan", "Alice", "Alicia", "Amara", "Amelia",
	"Andre", "Andrea", "Angela", "Anna", "Anthony", "Aria", "Arthur", "Ava", "Benjamin",
	"Bianca", "Brandon", "Brian", "Caleb", "Camila", "Carlos", "Caroline", "Charles", "Chloe",
	"Christopher", "Claire", "Daniel", "David", "Deborah", "Diana", "Dmitri", "Dylan",
	"Eleanor", "Elena", "Elias", "Elijah", "Emily", "Emma", "Eric", "Esther", "Ethan", "Evelyn",
	"Felix", "Fiona", "Gabriel", "Grace", "Hana", "Hannah", "Harper", "Henry", "Hugo", "Ian",
	"Imani", "Isaac", "Isabel", "Ivy", "Jack", "Jacob", "James", "Jasmine", "Javier", "Jessica",
	"Joanna", "John", "Jordan", "Joseph", "Julia", "Julian", "Kai", "Karen", "Keisha", "Kevin",
	"Laura", "Layla", "Leah", "Leo", "Liam", "Lily", "Lucas", "Lucy", "Luis", "Madison",
	"Malik", "Maria", "Marcus", "Maya", "Mei", "Michael", "Mia", "Naomi", "Nathan", "Nina",
	"Noah", "Nora", "Olivia", "Omar", "Owen", "Paul", "Priya", "Rachel", "Rafael", "Rosa",
	"Ruby", "Ryan", "Samuel", "Sara", "Sofia", "Stella", "Thomas", "Tyler", "Valeria", "Victor",
	"Violet", "William", "Yusuf", "Zoe",
}

// lastNames lists family names, drawn uniformly.
var lastNames = []string{
	"Adams", "Ahmed", "Allen", "Alvarez", "Anderson", "Bailey", "Baker", "Bennett", "Brooks",
	"Brown", "Campbell", "Carter", "Castillo", "Chen", "Clark", "Collins", "Cook", "Cooper",
	"Cruz", "Davis", "Diaz", "Edwards", "Evans", "Fischer", "Flores", "Foster", "Garcia",
	"Gomez", "Gonzalez", "Gray", "Green", "Gupta", "Hall", "Harris", "Hayes", "Hernandez",
	"Hill", "Howard", "Hughes", "Jackson", "James", "Jenkins", "Johnson", "Jones", "Kelly",
	"Khan", "Kim", "King", "Kowalski", "Lee", "Lewis", "Lopez", "Martin", "Martinez", "Mendoza",
	"Miller", "Mitchell", "Moore", "Morales", "Morgan", "Murphy", "Nakamura", "Nelson",
	"Nguyen", "O'Connor", "Ortiz", "Park", "Parker", "Patel", "Perez", "Peterson", "Phillips",
	"Price", "Ramirez", "Reed", "Reyes", "Richardson", "Rivera", "Roberts", "Robinson",
	"Rodriguez", "Rogers", "Ross", "Russell", "Sanchez", "Scott", "Shah", "Silva", "Smith",
	"Stewart", "Sullivan", "Tanaka", "Taylor", "Thomas", "Thompson", "Torres", "Turner",
	"Walker", "Ward", "Watson", "White", "Williams", "Wilson", "Wood", "Wright", "Young",
}

// streetNames lists street names, combined with a suffix and a house number.
var streetNames = []string{
	"Maple", "Oak", "Cedar", "Pine", "Elm", "Birch", "Willow", "Aspen", "Spruce", "Walnut",
	"Chestnut", "Hickory", "Magnolia", "Laurel", "Juniper", "Sycamore", "Poplar", "Cypress",
	"Hawthorn", "Alder", "Meadow", "Lake", "River", "Brook", "Spring", "Hill", "Ridge",
	"Valley", "Forest", "Park", "Garden", "Orchard", "Prairie", "Harbor", "Bay", "Canyon",
	"Summit", "Highland", "Sunset", "Sunrise", "Mill", "Church", "School", "Market", "Union",
	"Liberty", "Franklin", "Lincoln", "Washington", "Jefferson", "Madison", "Jackson", "Grant",
	"Main", "Center", "High", "Front", "North", "South", "East", "West", "Railroad", "Bridge",
	"Quarry", "Fox", "Heron", "Robin", "Sparrow",
}

// streetSuffixes lists USPS-style street suffix abbreviations.
var streetSuffixes = []string{
	"St", "Ave", "Rd", "Blvd", "Ln", "Dr", "Ct", "Pl", "Way", "Ter", "Pkwy", "Cir",
}

// cityPrefixes lists first halves of generated city names.
var cityPrefixes = []string{
	"Ash", "Bright", "Cedar", "Clear", "Copper", "Deer", "Eagle", "Elm", "Fair", "Fern", "Glen",
	"Gold", "Granite", "Green", "Hazel", "Iron", "Lake", "Maple", "Mill", "Oak", "Pine", "Red",
	"Rock", "Rose", "Silver", "Spring", "Stone", "Sun", "West", "Willow", "Wolf",
}

// citySuffixes lists second halves of generated city names, joined without a space.
var citySuffixes = []string{
	"brook", "dale", "field", "ford", "haven", "hill", "hurst", "land", "mont", "port", "ridge",
	"ton", "vale", "view", "ville", "wood",
}

// states lists USPS two-letter codes for the 50 states and the District of Columbia.
var states = []string{
	"AL", "AK", "AZ", "AR", "CA", "CO", "CT", "DE", "DC", "FL", "GA", "HI", "ID", "IL", "IN",
	"IA", "KS", "KY", "LA", "ME", "MD", "MA", "MI", "MN", "MS", "MO", "MT", "NE", "NV", "NH",
	"NJ", "NM", "NY", "NC", "ND", "OH", "OK", "OR", "PA", "RI", "SC", "SD", "TN", "TX", "UT",
	"VT", "VA", "WA", "WV", "WI", "WY",
}

// companyWords lists brand-like words for company names.
var companyWords = []string{
	"Acorn", "Anchor", "Apex", "Arbor", "Atlas", "Beacon", "Birch", "Blue", "Bright", "Canyon",
	"Cedar", "Cobalt", "Compass", "Copper", "Crescent", "Crystal", "Delta", "Ember",
	"Evergreen", "Falcon", "Fern", "Granite", "Harbor", "Horizon", "Indigo", "Juniper",
	"Keystone", "Lantern", "Linden", "Lumen", "Maple", "Meridian", "Mesa", "Northstar", "Oak",
	"Orbit", "Pebble", "Pine", "Prairie", "Quartz", "Redwood", "Ridge", "River", "Sable",
	"Silver", "Spruce", "Summit", "Tidal", "Timber", "Vertex", "Willow",
}

// companyIndustries lists industry words for company names.
var companyIndustries = []string{
	"Analytics", "Bakery", "Builders", "Consulting", "Design", "Dynamics", "Energy", "Foods",
	"Freight", "Health", "Labs", "Logistics", "Media", "Outfitters", "Robotics", "Software",
	"Studios", "Supply", "Systems", "Textiles", "Tools", "Ventures",
}

// companySuffixes lists legal-form suffixes for company names.
var companySuffixes = []string{
	"Inc.", "LLC", "Co.", "Group", "Partners", "Corp.",
}

// emailDomains lists domains reserved for documentation by RFC 2606 and RFC 6761; mail to them never reaches anyone.
var emailDomains = []string{
	"example.com", "example.org", "example.net",
}
