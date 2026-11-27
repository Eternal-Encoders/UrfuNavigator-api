package models

import "go.mongodb.org/mongo-driver/v2/bson"

type LinearGps struct {
	B1 float64 `bson:"b1" json:"b1"`
	B2 float64 `bson:"b2" json:"b2"`
	A  float64 `bson:"a" json:"a"`
}

type GpsPoint struct {
	X float64 `bson:"x" json:"x"`
	Y float64 `bson:"y" json:"y"`
}

type LinearMapping struct {
	X LinearGps `bson:"x" json:"x"`
	Y LinearGps `bson:"y" json:"y"`
}

type StabilForceGps struct {
	Point GpsPoint `bson:"point" json:"point"`
	Force GpsPoint `bson:"force" json:"force"`
}

type FloorGps struct {
	Altitude float64          `bson:"altitude" json:"altitude"`
	Linear   LinearMapping    `bson:"linear" json:"linear"`
	Forces   []StabilForceGps `bson:"forces" json:"forces"`
}

type Floor struct {
	BaseDBSchema `bson:",inline" json:",inline"`
	BuildingId   bson.ObjectID   `bson:"buildingId" json:"buildingId"`
	Elevation    float64         `bson:"elevation" json:"elevation"`
	Width        int32           `bson:"width" json:"width"`
	Height       int32           `bson:"height" json:"height"`
	Rooms        []bson.ObjectID `bson:"rooms" json:"rooms"`
	Services     []bson.ObjectID `bson:"services" json:"services"`
	Graph        []bson.ObjectID `bson:"graph" json:"graph"`
	Gps          *FloorGps       `bson:"gps" json:"gps,omitempty"`
}
