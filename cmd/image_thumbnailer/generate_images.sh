#!/usr/bin/bash
VENV=".venv"

echo "Clearing test images directory"
rm -rf test_images

echo "Creating python venv"
python -m venv $VENV

echo "Starting to activate python venv"
source $VENV/bin/activate 

echo "Installing requirements"
pip install -r requirements.txt

echo "Running python script"
python image_generator.py $1 

echo "Deactivating python venv"
deactivate
