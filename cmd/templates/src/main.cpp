#include "ArduLite.h"

int main() {

    Digital led(13, OUT);

    while (true) {
        led.toggle();
        wait(500);
    }
    
}