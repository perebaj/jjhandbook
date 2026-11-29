# Hardware & Robotics Projects 2027

Seventeen hardware, sensing, control, and robotics projects ordered from `LVL 1` to `LVL 5` so each build reuses the bench gear and skills of the ones before. Mirrors the public lab roadmap at [perebaj.github.io/lab](https://perebaj.github.io/lab).

| # | LVL | Project | Main new skill | Key project-specific hardware |
|---|---|---|---|---|
| 1 | 1/5 | Analog guitar pedal | Soldering, transistor biasing, enclosures | Fuzz Face kit / PedalPCB, Hammond 1590B |
| 2 | 2/5 | UHF RFID lighter gate | 860–960 MHz EPC Gen2 RFID, circular-polarized antenna | YRM100 UHF reader, 5–9 dBi antenna, ESP32, reed switch |
| 3 | 2/5 | Small CNC mill | Steppers, FluidNC / grblHAL firmware, CAM | 3018-class mill → FluidNC + TMC2209 → Root 4 Lite / PrintNC |
| 4 | 3/5 | Laser surround sound | Optical audio modulation, DSP crossovers, enclosures | Class-1 red lasers, TOSLINK RX, Dayton drivers, 4-ch amp + DSP |
| 5 | 3/5 | Class D amplifier | Switching power, LC output filters, audio measurement | TPA3116D2 → TPA3255 PFFB, 48 V PSU, dummy load, Scarlett Solo |
| 6 | 3/5 | Laser warning receiver | Fast photodiode TIAs, optical bandpass filters, AoA & PRF | 4-quadrant Si/InGaAs photodiodes, fast TIA op-amps, STM32 |
| 7 | 3/5 | Counter-surveillance sweep kit | Wideband RF log-detector layout, BLE/Wi-Fi scan, optics | AD8317/AD8318 (1 MHz–8 GHz), ESP32-S3, pulsed red LED ring |
| 8 | 3/5 | Environmental & radiation sensor node | 400 V Geiger bias or PIN diode, MOX gas calibration, LoRa | Geiger-Müller tube, BME688/SGP41 + PM2.5, ESP32 + LoRa |
| 9 | 4/5 | Geometric RF filter | Microstrip design, 3D EM simulation, S-parameters | LiteVNA-64 (50 kHz–6.3 GHz), SMA connectors, FR-4 → Rogers |
| 10 | 4/5 | High-current BLDC controller | FOC, gate drive, phase-current sensing, thermal | ST B-G431B-ESC1, Flipsky 75100 (VESC), 6374 motor, diff probe |
| 11 | 4/5 | Custom flight controller | IMU fusion, DShot ESC protocols, CRSF, embedded firmware | SpeedyBee F405 V4, 5" quad kit, 4S LiPos, RadioMaster ELRS |
| 12 | 4/5 | Star-tracker celestial navigation | Star centroiding, geometric hashing, Wahba's problem (SVD) | Global-shutter mono camera (or Pi HQ), 25–50 mm lens, Pi/Jetson |
| 13 | 4/5 | Underwater acoustic modem | 20–40 kHz acoustics, FSK / chirp-spread-spectrum, DSP | 2× waterproof ultrasonic piezos, TX driver, RX preamp, STM32 |
| 14 | 4/5 | Multispectral camouflage detector | IR-cut removal, 850 nm narrowband filtering, NDVI / NIR | 2× synced cameras (RGB + NoIR 850 nm), rigid mount, Pi/Jetson |
| 15 | 5/5 | Balancing double pendulum | System ID, LQR / MPC state-feedback control, 1 kHz loop | Reuses #10 BLDC driver, MGN12 rail, AS5048A SPI encoders |
| 16 | 5/5 | Autonomous drone missions | PX4 SITL, ROS 2, Gazebo, ArUco/YOLO, OpenTelemetry | Zero hardware to start (Docker) → Pixhawk HITL → quad |
| 17 | 5/5 | Self-righting robot (RL) | Reinforcement learning, domain randomization, sim-to-real | IMU + servo/BLDC limbs on 3D-printed frame |

Projects 16 and 17 start in simulation (`Docker`, `MuJoCo`, `Isaac Lab`) and can run in parallel with any hardware build.

## Shared bench & sourcing

All shared instruments, discrete component assortments, Brazilian suppliers, R$ prices, Remessa Conforme rules, 220 V (Florianópolis) constraints, and phased upgrades live in [`mini-almoxarifado.md`](../mini-almoxarifado.md) — kept as the single source of truth so prices and stock don't drift across files.

**Safety rule for the whole bench:** an AC-powered bench scope's ground clip is tied to mains earth. Never clip it onto a bridged amp output, a switch node, or a high-side point. Use two channels with `A−B` math, a battery-floated circuit, or a differential probe.

---

## 1. Analog guitar pedal

Lowest risk (9 V), so it's the best place to learn soldering, transistor biasing, and signal tracing.

- **First kit:** a Fuzz Face-style kit (StompBoxParts) or a simple boost. Next, bare PCBs from PedalPCB or Aion FX, with parts from Tayda / Proesi.
- **Enclosure:** Hammond 1590B or 125B (Tayda drills them), footswitch, jacks, and pots.
- **Test:** a 9 V center-negative supply, an amp or headphone amp, and a DIY audio probe (a coupling capacitor into an amp).
- **Software:** LTspice (with ElectroSmash's circuit analyses as a reference) and KiCad. Avoid stripboard for the first build, because it's a common cause of pedals that don't work.
- **Protection:** add a reverse-polarity diode on the 9 V input.

## 2. UHF RFID lighter gate

Tag every lighter at home with a passive UHF RFID sticker and mount a doorway gate — if a guest walks out with a lighter in their pocket, an alarm fires.

- **Reader & antenna:** YRM100 UHF reader module (860–960 MHz EPC Gen2) paired with a 5–9 dBi circular-polarized antenna. Cheap 13.56 MHz RC522 readers only reach ~3 cm; UHF Gen2 reaches 1–5 m.
- **Tags:** passive UHF stickers plus on-metal UHF tags for metallic lighters.
- **Trigger gating:** ESP32 over UART gated by a door reed switch so lighters sitting on a nearby couch don't trigger false alarms.
- **Software:** ESP32 firmware, UART tag parser, Wi-Fi alert webhook / buzzer.

## 3. Small CNC mill

One cheap machine mills PCBs well and aluminium badly. Rigid aluminium machines cost 3–5× more, so plan for two machines over time.

- **Phase 1, the PCB machine:** a 3018-class machine with limit switches, a Z-probe, and an E-stop (Genmitsu 3018-PROVer V2 or local 3018 Pro), 20° 0.1 mm V-bits, 0.8/1.0 mm drills, 1/8" end mills, FR1 copper-clad (kinder to bits than FR4), MDF spoilboard, and double-sided tape.
- **Phase 2, the firmware work:** replace the stock GRBL board with an ESP32 FluidNC board (6-Pack, Jackpot, PiBot) and TMC2209 drivers (or design your own FluidNC controller in KiCad), upgrade to a 500 W ER11 spindle under PWM, and test grblHAL on the same hardware.
- **Phase 3, the aluminium machine:** Root 4 Lite (ballscrews) or PrintNC (steel tube, stiffest hobby option) with TMC5160/external drivers, 48 V bus, and a 1.5 kW 220 V VFD spindle over Modbus. Keep the 3018 for PCBs.
- **Software:** FreeCAD (grbl post-processor) or Fusion Personal for CAD/CAM; KiCad → `pcb2gcode` (Makefile-friendly) or FlatCAM; `bCNC` or UGS for PCB auto-levelling.
- **Workshop:** shop vac at the cut and a PFF2 mask when milling FR4 (fibreglass dust irritates the lungs), safety glasses, earmuffs, and an enclosure early in an apartment.
- **Mill or order?** Mill single-sided through-hole boards and same-day RF test coupons; order from JLCPCB for fine-pitch, multi-layer, high-current, or keep-forever boards.

## 4. Laser surround sound

Wireless surround sound with zero visible cables — encoding SPDIF/TOSLINK audio onto Class-1 red lasers bounced off the ceiling into Dayton Audio speaker towers.

- **Optical link:** Class-1 eye-safe red laser diodes, TOSLINK optical receivers, and alignment mounts printed on the Bambu Lab A1 mini.
- **Audio & acoustics:** Dayton TCP115-4 / ND25FA-4 drivers, 4-channel amplifier, per-channel DSP crossover, and acrylic/3D-printed enclosures filled with plaster-of-Paris + PVA and acoustic wool for dead, non-resonant cabinets.
- **Software:** DSP crossover tuning, 3D CAD, REW for room/speaker response.

## 5. Class D amplifier

Its output is a fast square wave (~400–600 kHz). Measuring it like a normal amp gives wrong numbers or damages gear.

- **Path:** a TPA3116D2 board (24 V) to learn → a 3E Audio TPA3255 PFFB module as the reference → your own PCB following TI EVM layout guidance.
- **Supply:** a closed-frame 48 V supply (e.g. Mean Well LRS-350-48) with a fuse.
- **Test:**
  - Dummy load: 2× 4–8 Ω aluminium-clad resistors (100–300 W) on a heatsink.
  - USB audio interface (Focusrite Scarlett Solo) with REW.
  - DIY passive measurement filter: an LC low-pass copied from the Audio Precision AUX-0025, flat to 20 kHz. Without it, distortion readings are meaningless.
- **Software:** LTspice (TI publishes TPA3xxx models), KiCad, REW.
- **PCB:** 2 oz copper at JLCPCB for the high-current paths.
- **Safety:** both speaker terminals are live (bridged / BTL output). Enclose the 220 V mains side and earth the chassis.

## 6. Laser warning receiver

Multi-quadrant optical receiver that detects incoming visible and near-IR laser beams, estimates angle of arrival (AoA), and measures pulse repetition frequency (PRF) in microseconds.

- **Front end:** 4-quadrant Si / InGaAs photodiode array behind optical visible/IR bandpass filters feeding a high-speed transimpedance amplifier (TIA) stage.
- **Capture:** high-speed comparator + peak detector feeding STM32 hardware timer capture channels for microsecond PRF measurement and quadrant ratio AoA estimation.
- **Software:** LTspice (TIA stability and phase-margin simulation), KiCad, STM32 firmware.
- **Safety & testing:** test on the bench with Class-1 red pointers and modulated IR remote emitters before tuning microsecond pulse capture.

## 7. Counter-surveillance sweep kit

Pocket multi-modal RF and optical inspection tool combining a wideband log RF power detector, Wi-Fi/BLE beacon scanner, and pulsed red-LED optical lens finder.

- **RF front end:** AD8317 / AD8318 logarithmic RF power detector (1 MHz–8 GHz) with a wideband PCB antenna.
- **Digital & optics:** ESP32-S3 (promiscuous BLE/Wi-Fi scanner + RSSI direction-finding), OLED display, and a pulsed red LED ring + viewfinder for retro-reflective camera lens detection.
- **Layout rule:** shield the log-detector front end and keep the RF trace short so the detector doesn't pick up the ESP32's own Wi-Fi radio.
- **Software:** ESP32 firmware, KiCad.

## 8. Environmental & radiation sensor node

Autonomous CBRN-inspired field-monitoring node combining ionizing radiation detection with a multi-gas and particulate sensor array — streaming calibrated telemetry over LoRa and OpenTelemetry.

- **Radiation:** Geiger-Müller tube with a 400 V bias supply (or PIN photodiode detector) logging continuous background counts per minute (CPM).
- **Air quality:** BME688 / SGP41 VOC + CO/NO₂ + PM2.5 particulate sensors.
- **Telemetry & housing:** ESP32 + LoRa radio inside a weatherproof enclosure, exporting metrics via OpenTelemetry.
- **Layout rule:** isolate the 400 V Geiger bias rail cleanly on the PCB with proper creepage/clearance.

## 9. Geometric RF filter

At 1–2 GHz the copper shape is the component, and a scope can't show a 2 GHz response. A VNA (vector network analyzer) is the core tool.

- **VNA:** LiteVNA-64 (50 kHz–6.3 GHz, from the official store; clones are common). The NanoVNA-H4 stops at 1.5 GHz, below where hairpin and interdigital filters usually sit.
- **Accessories:** bundled calibration kit, two good SMA cables, through adapters, and SMA edge-launch connectors.
- **Order of builds:** a 5th-order stepped-impedance lowpass at 1–2 GHz first, then a hairpin bandpass.
- **PCB:** start on plain FR-4 at JLCPCB (fine for learning up to ~3 GHz), then move to Rogers RO4350B when you want simulation and measurement to match closely. Controlled impedance at JLCPCB needs 4+ layers.
- **Software:** Qucs-S 25.1+, openEMS (3D EM solver in Python), Sonnet Lite, KiCad, `scikit-rf` (compare simulated vs. measured `.s2p` files).
- **Later:** tinySA Ultra (spectrum analyzer; also useful for Class D EMI).

## 10. High-current BLDC controller

Buy a working low-current board, then a working high-current one, then design your own. Each step adds one new risk.

- **Learning board:** ST B-G431B-ESC1 (works with SimpleFOC and ST MCSDK), or SimpleFOC Mini for gimbal motors (also suits the pendulum).
- **High-current reference:** Flipsky 75100 (VESC-based, open schematics).
- **Test motors:** Flipsky 6374 190KV for high current, and a GM4108-class gimbal motor for low current. Clamp them down.
- **Power:** high-power bench PSU with current limit + brake resistor for motor regen during development; fused 6S pack only for sustained tests above 18 A.
- **Measurement:** inline DC wattmeter first; later a Hantek CC-65 current clamp and a Micsig DP750-100 differential probe before any gate-drive debugging.
- **Load:** two motors back to back (second VESC in current-brake mode) + load cell on a printed lever arm for torque.
- **Safety:** inline fuse above test current, anti-spark XT90-S connector, physical kill switch on the DC bus, eye protection on first power-up (FETs fail short and bus caps stay charged).
- **Software:** VESC Tool, SimpleFOC Studio, STM32CubeIDE, LTspice, KiCad.

## 11. Custom flight controller

Fly a stock Betaflight board first, then run your own firmware on that same board, then design your own PCB.

- **Stack:** SpeedyBee F405 V4 (STM32F405 + ICM-42688-P IMU + 55 A 4-in-1 ESC). F405 is the best-documented target; skip RP2040 for a real FC due to thin timer/DMA support for DShot.
- **Airframe & power:** 5" carbon frame, 4× 2207 ~1950KV motors, 5" props, 3–4× 4S 1300–1500 mAh LiPos (bought locally), ToolkitRC M7 or ISDT 608AC charger.
- **Radio & debug:** RadioMaster Pocket ELRS + RP1/RP2 receiver (CRSF over UART is clean to parse; note ANATEL rules), ST-Link V3MINIE or Raspberry Pi Debug Probe.
- **Testing & LiPo safety:** props off on the bench always, smoke stopper on first power-up, tether/gimbal rig for prop-on tests, arm switch + failsafe before first prop-on test, charge only in a LiPo bag/ammo can, storage-charge to 3.8 V/cell, discard puffed packs.
- **Software & references:** `madflight`, `dRehmFlight`, `stm32flight`, STM32CubeIDE (or Rust + Embassy + `probe-rs`), Betaflight Blackbox Explorer.

## 12. Star-tracker celestial navigation

Lost-in-space attitude determination from the night sky — capturing star fields, matching geometric star triangles against the Hipparcos catalog, and solving 3D orientation with zero GPS or magnetometer.

- **Optics & compute:** global-shutter monochrome camera (or Raspberry Pi HQ cam), fast 25–50 mm C-mount lens, 3D-printed lens baffle, Raspberry Pi or Jetson.
- **Software:** Python, OpenCV, Hipparcos catalog, NumPy / SVD (Wahba's problem → quaternion attitude).
- **Validation:** verify the lost-in-space solver on synthetic star fields with injected sensor noise before taking it under the real night sky.

## 13. Underwater acoustic modem

Wireless data link through water where RF dies instantly — modulating digital packets onto 20–40 kHz acoustic carriers using piezoelectric transducers and multipath-resistant DSP.

- **Hardware:** 2× waterproof ultrasonic piezo transducers, push-pull TX driver, low-noise op-amp RX preamp, STM32 / Teensy ADC-DAC.
- **Software:** GNU Radio, STM32 DSP (FSK / chirp-spread-spectrum modulation, matched filtering, FEC).
- **Testing:** start with chirp-spread-spectrum or slow FSK in a water tank — echoes off tank walls are brutal without multipath handling.

## 14. Multispectral camouflage detector

Dual-band RGB + Near-Infrared (850 nm) camera rig that computes vegetation/reflectance ratios (NDVI-style) to separate living foliage from painted fabrics and synthetic materials.

- **Hardware:** 2× synchronized cameras (standard RGB + NoIR with 850 nm narrowband bandpass filter), rigid 3D-printed dual-camera mount, Raspberry Pi / Jetson.
- **Software:** OpenCV, Python, radiometric calibration & image registration.
- **Physics hook:** chlorophyll reflects strongly at 850 nm while most synthetic paints absorb it, making false-color NIR overlays pop immediately.

## 15. Balancing double pendulum

Milestones: single pendulum → swing-up → full double pendulum stabilized at 500 Hz–1 kHz.

- **Actuator:** start with a reaction-wheel pendulum (reusing SimpleFOC hardware from #10), then a cart on a linear rail driven by a BLDC + GT2 belt (steppers lose steps on fast reversals and give no torque control).
- **Encoders & mechanics:** AS5600 (I2C) for single pendulum, AS5048A (SPI) or optical quadrature encoder for double, slip ring at the middle joint, ~1 m 2020/2040 extrusion or MGN12 rail (bought locally), 608 bearings, 8 mm shaft, limit switches.
- **MCU:** Nucleo-G431/F446 or Teensy 4.x with hardware quadrature timers.
- **Software:** SymPy (model), `python-control` (`lqr`/`dlqr`), CasADi / `do-mpc`, MuJoCo, PlotJuggler, custom Go host logger.

## 16. Autonomous drone missions (Nectar SDK)

Starts with zero hardware, prioritizing the Linux Foundation / Dronecode stack (**PX4**, **Pixhawk**, **MAVLink**, **MAVSDK**, **QGroundControl**, **Zephyr**, **OpenTelemetry**) paired with ROS 2, Gazebo, and [Black Bee Drones' Nectar SDK](https://black-bee-drones.github.io/nectar-sdk/).

Full stack choices, sim-vs-hardware test boundaries, phased plan, and contribution notes live in [autonomous-drone/README.md](./autonomous-drone/README.md).

## 17. Self-righting robot (RL)

Knock it over, lay it flat on the floor, and it figures out how to stand back up on its own — reinforcement learning policies trained in simulation and transferred to hardware.

- **Hardware:** IMU + servo or BLDC joint actuators on a 3D-printed frame (reusing the Bambu Lab A1 mini and SimpleFOC / BLDC experience from #10).
- **Software:** MuJoCo, NVIDIA Isaac Lab, PyTorch.
- **Sim-to-real:** train contact-rich recovery policies across randomized friction, mass, and actuator latency so the policy survives real floors.
