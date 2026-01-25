/*
    Created by Ajang Rahmat (email: ajangrahmat@gmail.com),
    Kelas Robot PT AViSha Inovasi Indonesia.
*/

#ifndef ARDULITE_DIGITAL_H
#define ARDULITE_DIGITAL_H

#include <avr/interrupt.h>

// Define an enum to specify pin direction
enum Direction {
    IN,  // Input mode
    OUT  // Output mode
};

// Class to control digital pins
class Digital {
private:
    uint8_t pin; // The pin number being used
public:
    // Constructor to initialize the digital pin
    inline Digital(uint8_t pin, Direction dir);

    // Function to turn the pin on (set HIGH)
    inline void on();

    // Function to turn the pin off (set LOW)
    inline void off();

    // Function to write a value to the pin (HIGH/LOW)
    inline void write(bool value);

    // Function to read the value from the pin
    inline bool read();

    // Function to toggle the pin (blink effect)
    inline void toggle();
};

// INLINE IMPLEMENTATION
inline Digital::Digital(uint8_t pin, Direction dir) {
  this->pin = pin;
  if (dir == OUT) {
  #if defined(__AVR_ATmega48__) || defined(__AVR_ATmega88__) || defined(__AVR_ATmega168__) || defined(__AVR_ATmega328P__) || defined(__AVR_ATmega328PB__)
    if (pin >= 14 && pin <= 19) {
      DDRC |= (1 << (pin - 14));
    } else if (pin >= 8) {
      DDRB |= (1 << (pin - 8));
    } else {
      DDRD |= (1 << pin);
    }
  #endif
  #if defined(__AVR_ATmega8__) || defined(__AVR_ATmega16__) || defined(__AVR_ATmega32__)
    if (pin >= 0 && pin <= 7) {
      DDRD |= (1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      DDRB |= (1 << (pin - 8));
    } else if (pin >= 14 && pin <= 19) {
      DDRC |= (1 << (pin - 14));
    }
  #endif
  #if defined(__AVR_ATmega1280__) || defined(__AVR_ATmega2560__)
    if (pin >= 22 && pin <= 29) {
      DDRA |= (1 << (pin - 22));
    } else if (pin >= 0 && pin <= 7) {
      DDRG |= (1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      DDRH |= (1 << (pin - 8));
    } else if (pin >= 14 && pin <= 21) {
      DDRJ |= (1 << (pin - 14));
    } else if (pin >= 38 && pin <= 41) {
      DDRL |= (1 << (pin - 38));
    }
  #endif
  } else if (dir == IN) {
    if (pin >= 14 && pin <= 19) {
      DDRC &= ~(1 << (pin - 14));
    } else if (pin >= 8) {
      DDRB &= ~(1 << (pin - 8));
    } else {
      DDRD &= ~(1 << pin);
    }
  }
}

inline void Digital::on() {
  #if defined(__AVR_ATmega48__) || defined(__AVR_ATmega88__) || defined(__AVR_ATmega168__) || defined(__AVR_ATmega328P__) || defined(__AVR_ATmega328PB__)
    if (pin >= 14 && pin <= 19) {
      PORTC |= (1 << (pin - 14));
    } else if (pin >= 8) {
      PORTB |= (1 << (pin - 8));
    } else {
      PORTD |= (1 << pin);
    }
  #endif
  #if defined(__AVR_ATmega8__) || defined(__AVR_ATmega16__) || defined(__AVR_ATmega32__)
    if (pin >= 0 && pin <= 7) {
      PORTD |= (1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      PORTB |= (1 << (pin - 8));
    } else if (pin >= 14 && pin <= 19) {
      PORTC |= (1 << (pin - 14));
    }
  #endif
  #if defined(__AVR_ATmega1280__) || defined(__AVR_ATmega2560__)
    if (pin >= 22 && pin <= 29) {
      PORTA |= (1 << (pin - 22));
    } else if (pin >= 0 && pin <= 7) {
      PORTG |= (1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      PORTH |= (1 << (pin - 8));
    } else if (pin >= 14 && pin <= 21) {
      PORTJ |= (1 << (pin - 14));
    } else if (pin >= 38 && pin <= 41) {
      PORTL |= (1 << (pin - 38));
    }
  #endif
}

inline void Digital::off() {
  #if defined(__AVR_ATmega48__) || defined(__AVR_ATmega88__) || defined(__AVR_ATmega168__) || defined(__AVR_ATmega328P__) || defined(__AVR_ATmega328PB__)
    if (pin >= 14 && pin <= 19) {
      PORTC &= ~(1 << (pin - 14));
    } else if (pin >= 8) {
      PORTB &= ~(1 << (pin - 8));
    } else {
      PORTD &= ~(1 << pin);
    }
  #endif
  #if defined(__AVR_ATmega8__) || defined(__AVR_ATmega16__) || defined(__AVR_ATmega32__)
    if (pin >= 0 && pin <= 7) {
      PORTD &= ~(1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      PORTB &= ~(1 << (pin - 8));
    } else if (pin >= 14 && pin <= 19) {
      PORTC &= ~(1 << (pin - 14));
    }
  #endif
  #if defined(__AVR_ATmega1280__) || defined(__AVR_ATmega2560__)
    if (pin >= 22 && pin <= 29) {
      PORTA &= ~(1 << (pin - 22));
    } else if (pin >= 0 && pin <= 7) {
      PORTG &= ~(1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      PORTH &= ~(1 << (pin - 8));
    } else if (pin >= 14 && pin <= 21) {
      PORTJ &= ~(1 << (pin - 14));
    } else if (pin >= 38 && pin <= 41) {
      PORTL &= ~(1 << (pin - 38));
    }
  #endif
}

inline void Digital::write(bool value) {
  if (value) {
    on();
  } else {
    off();
  }
}

inline void Digital::toggle() {
  #if defined(__AVR_ATmega48__) || defined(__AVR_ATmega88__) || defined(__AVR_ATmega168__) || defined(__AVR_ATmega328P__) || defined(__AVR_ATmega328PB__)
    if (pin >= 14 && pin <= 19) {
      PORTC ^= (1 << (pin - 14));
    } else if (pin >= 8) {
      PORTB ^= (1 << (pin - 8));
    } else {
      PORTD ^= (1 << pin);
    }
  #endif
  #if defined(__AVR_ATmega8__) || defined(__AVR_ATmega16__) || defined(__AVR_ATmega32__)
    if (pin >= 0 && pin <= 7) {
      PORTD ^= (1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      PORTB ^= (1 << (pin - 8));
    } else if (pin >= 14 && pin <= 19) {
      PORTC ^= (1 << (pin - 14));
    }
  #endif
  #if defined(__AVR_ATmega1280__) || defined(__AVR_ATmega2560__)
    if (pin >= 22 && pin <= 29) {
      PORTA ^= (1 << (pin - 22));
    } else if (pin >= 0 && pin <= 7) {
      PORTG ^= (1 << pin);
    } else if (pin >= 8 && pin <= 13) {
      PORTH ^= (1 << (pin - 8));
    } else if (pin >= 14 && pin <= 21) {
      PORTJ ^= (1 << (pin - 14));
    } else if (pin >= 38 && pin <= 41) {
      PORTL ^= (1 << (pin - 38));
    }
  #endif
}

inline bool Digital::read() {
  #if defined(__AVR_ATmega48__) || defined(__AVR_ATmega88__) || defined(__AVR_ATmega168__) || defined(__AVR_ATmega328P__) || defined(__AVR_ATmega328PB__)
    if (pin >= 14 && pin <= 19) {
      return (PINC & (1 << (pin - 14))) != 0;
    } else if (pin >= 8) {
      return (PINB & (1 << (pin - 8))) != 0;
    } else {
      return (PIND & (1 << pin)) != 0;
    }
  #endif
  #if defined(__AVR_ATmega8__) || defined(__AVR_ATmega16__) || defined(__AVR_ATmega32__)
    if (pin >= 0 && pin <= 7) {
      return (PIND & (1 << pin)) != 0;
    } else if (pin >= 8 && pin <= 13) {
      return (PINB & (1 << (pin - 8))) != 0;
    } else if (pin >= 14 && pin <= 19) {
      return (PINC & (1 << (pin - 14))) != 0;
    }
  #endif
  #if defined(__AVR_ATmega1280__) || defined(__AVR_ATmega2560__)
    if (pin >= 22 && pin <= 29) {
      return (PINA & (1 << (pin - 22))) != 0;
    } else if (pin >= 0 && pin <= 7) {
      return (PING & (1 << pin)) != 0;
    } else if (pin >= 8 && pin <= 13) {
      return (PINH & (1 << (pin - 8))) != 0;
    } else if (pin >= 14 && pin <= 21) {
      return (PINJ & (1 << (pin - 14))) != 0;
    } else if (pin >= 38 && pin <= 41) {
      return (PINL & (1 << (pin - 38))) != 0;
    }
  #endif
  return false;
}

#endif // ARDULITE_H