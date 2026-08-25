#!/bin/bash

echo "------------------ CMD ------------------"
echo "              go work sync               "
echo "-----------------------------------------"
echo "         Sync the go.mod files           "
echo "-----------------------------------------"
sleep 2
go work sync
sleep 3
echo ""

echo "------------------ CMD ------------------"
echo "          bazel run //:gazelle           "
echo "-----------------------------------------"
echo "     Run gazelle to update project       "
echo "-----------------------------------------"
sleep 2
bazel run //:gazelle
sleep 3
echo ""

echo "------------------ CMD ------------------"
echo "             bazel mod tidy              "
echo "-----------------------------------------"
echo "         Baze sync dependencies          "
echo "-----------------------------------------"
sleep 2
bazel mod tidy
sleep 2
echo ""
echo "------------------------------------- END"
