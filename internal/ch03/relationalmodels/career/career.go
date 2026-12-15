// Package career
package career

/**
*
*  - CRUD each table
*  - Master CRUD
*  -
*  - Searches -> job title, school name, region
*
 */

type User struct {
	userId    int
	firstName string
	lastName  string
	photoUrl  string
	region    Region
	headline  string
}

type Region struct {
	id         int
	regionName string
}
