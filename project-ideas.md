# Project ideas

I'm always thinking in something new to implement. But sometimes I forget them. Documenting...

# Esaj Collector

Centralize all information about law courts in Brazil. It's a big project. Starting simple with a crawler to collect data from the Esaj website.
Enrich the data, capturing the hide information from the PDFs.
Serve the data in a REST API.

# Jammer

Play some notes in your Guitar and jammer will complement your music using AI.

References:
- https://github.com/schollz/PIanoAI
- https://infinitedigits.co/tinker/piano-ai/


# Trigger a spotify song using a voice command

# Sentiment analysis using the leaked list of influencers ✅

# Museum guide

# Take care of my plants using embedded systems

# Star-Tracker Celestial Navigation

Lost-in-space attitude determination from the night sky — capturing star fields, matching geometric star triangles against the Hipparcos catalog, and solving 3D orientation with zero GPS or magnetometer.

- **New skill:** Star centroiding, geometric hashing, Wahba’s problem (SVD / quaternion attitude estimation) & low-light optics.
- **Hardware:** Global-shutter monochrome camera (or Raspberry Pi HQ cam), fast 25–50 mm C-mount lens, lens baffle, Raspberry Pi / Jetson.
- **Software:** Python, OpenCV, Hipparcos, NumPy / SVD.

# Underwater Acoustic Modem

Wireless data link through water where RF dies instantly — modulating digital packets onto 20–40 kHz acoustic carriers using piezoelectric transducers, analog front-ends, and multipath-resistant DSP.

- **New skill:** Underwater acoustics, FSK / chirp-spread-spectrum modulation, analog RX preamps, matched filtering & FEC.
- **Hardware:** 2× waterproof ultrasonic piezo transducers, push-pull TX driver, low-noise op-amp RX preamp, STM32 / Teensy ADC-DAC.
- **Software:** DSP, FSK / Chirp, STM32, GNU Radio.

# Laser Warning Receiver

Multi-quadrant optical receiver that detects incoming visible and near-IR laser beams, estimates angle of arrival (AoA), and measures pulse repetition frequency (PRF) in microseconds.

- **New skill:** High-speed photodiode transimpedance amplifiers (TIA), optical bandpass filtering, peak detection & AoA estimation.
- **Hardware:** 4-quadrant Si / InGaAs photodiode array, fast op-amp TIA stage, optical IR/visible filters, high-speed comparator + STM32 timer capture.
- **Software:** LTspice, KiCad, STM32, Analog TIA.

# Multispectral Camouflage Detector

Dual-band RGB + Near-Infrared (850 nm) camera rig that computes vegetation/reflectance ratios (NDVI-style) to separate living foliage from painted fabrics and synthetic materials invisible to the naked eye.

- **New skill:** Multispectral optical alignment, IR-cut removal, narrowband 850 nm filtering, radiometric calibration & image registration.
- **Hardware:** 2× synchronized cameras (standard RGB + NoIR with 850 nm bandpass filter), rigid dual-camera mount, Jetson / Pi.
- **Software:** OpenCV, NDVI / NIR, Python, Calibration.

# Counter-Surveillance Sweep Kit

Pocket multi-modal RF and optical inspection tool combining a wideband log RF power detector, Wi-Fi/BLE beacon scanner, and pulsed red-LED optical lens finder to locate hidden transmitters and cameras.

- **New skill:** Wideband RF log-detector layout, RSSI direction-finding, BLE/Wi-Fi promiscuous scanning & retro-reflective optics.
- **Hardware:** AD8317 / AD8318 log RF detector (1 MHz–8 GHz), wideband PCB antenna, ESP32-S3, pulsed red LED ring + viewfinder, OLED display.
- **Software:** ESP32, RF Power, BLE / Wi-Fi, KiCad.

# Environmental & Radiation Sensor Node (CBRN-inspired)

Autonomous field-monitoring node combining ionizing radiation detection with a multi-gas and particulate sensor array — streaming calibrated environmental telemetry over LoRa / OpenTelemetry.

- **New skill:** High-voltage Geiger-Müller bias (400 V) or PIN-diode spectroscopy, electrochemical/MOX gas calibration, low-power telemetry.
- **Hardware:** Geiger-Müller tube (or PIN photodiode detector), BME688 / SGP41 VOC + CO/NO₂ + PM2.5 sensors, ESP32 + LoRa radio, weatherproof enclosure.
- **Software:** ESP32, LoRa, OpenTelemetry, KiCad.
