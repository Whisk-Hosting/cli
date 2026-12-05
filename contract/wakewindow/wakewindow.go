package wakewindow

import "time"

const Confirm = 60 * time.Second

const Grace = SubnetQuarantine / 2

const SubnetQuarantine = 10 * time.Minute
