# To build podman image
podman build -t food_delivery_application .

# to run the container
podman run --rm -p 8081:8081 --network demo-network --name food_delivery_application food_delivery_application