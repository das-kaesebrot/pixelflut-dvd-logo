use core::time;
use std::{
    collections::VecDeque, io::Write, net::TcpStream, sync::{Arc, Mutex, RwLock}, thread::{self, JoinHandle}
};

use crossbeam_channel::unbounded;
use image::RgbaImage;

pub struct DrawingHandler {
    offset: Arc<RwLock<(i16, i16)>>,

    canvas_size: Arc<(i16, i16)>,

    thread_handles: Vec<JoinHandle<()>>,

    signal_shutdown: Arc<RwLock<bool>>,

    tcp_stream: Arc<Mutex<TcpStream>>,

    image: Arc<RwLock<RgbaImage>>,
}

impl DrawingHandler {
    pub fn new(
        canvas_size: (i16, i16),
        offset: (i16, i16),
        stream: TcpStream,
        image: RgbaImage,
    ) -> Self {
        Self {
            offset: Arc::new(RwLock::new(offset)),
            thread_handles: vec![],
            canvas_size: Arc::new(canvas_size),
            signal_shutdown: Arc::new(RwLock::new(false)),
            tcp_stream: Arc::new(Mutex::new(stream)),
            image: Arc::new(RwLock::new(image)),
        }
    }

    pub fn start_threads(&mut self, num_threads: u32) {
        log::info!("Spawning {} threads", num_threads);
        
        let (sender, receiver) = unbounded();

        for i in 0..num_threads {
            let signal_shutdown_clone = Arc::clone(&self.signal_shutdown);

            let thread_index = i.clone() as i16;
            let num_threads_i16 = num_threads as i16;

            log::info!("Spawned thread #{}", thread_index);

            let offset = Arc::clone(&self.offset);
            let image = Arc::clone(&self.image);
            let canvas_size = Arc::clone(&self.canvas_size);

            let local_sender = sender.clone();

            self.thread_handles.push(thread::spawn(move || {
                loop {
                    // check whether we should shutdown
                    let shutdown_result = signal_shutdown_clone.read();
                    if shutdown_result.is_ok_and(|v| *v == true) {
                        log::info!("Got shutdown signal, stopping drawing #{}", thread_index);
                        break;
                    }

                    let offset_mutex = offset.read().unwrap();
                    let image_mutex = image.read().unwrap();

                    for (pixel_x, pixel_y, rgb_values) in image_mutex.enumerate_pixels() {
                        let x: i16 = pixel_x as i16 + offset_mutex.0;
                        let y: i16 = pixel_y as i16 + offset_mutex.1;

                        if x % num_threads_i16 != thread_index || y % num_threads_i16 != thread_index {
                            continue;
                        }

                        // starting to become transparent --> don't draw, skip pixel
                        if rgb_values[3] <= 240 {
                            log::debug!(
                                "Skip [{x}, {y}] because of transparency [{}, {}, {}, {}]",
                                rgb_values.0[0],
                                rgb_values.0[1],
                                rgb_values.0[2],
                                rgb_values.0[3]
                            );
                            continue;
                        }

                        /*
                        // only draw every n rows/columns
                        if x % field_to_draw != 0 || y % field_to_draw != 0 {
                            continue;
                        }
                        */

                        // skip if we're outside of canvas bounds
                        if (x as i16) > canvas_size.0 as i16 {
                            continue;
                        }

                        if (y as i16) > canvas_size.1 as i16 {
                            continue;
                        }

                        if x < 0 || y < 0 {
                            continue;
                        }

                        let command = format!(
                            "PX {} {} {:02X}{:02X}{:02X}\n",
                            x, y, rgb_values[0], rgb_values[1], rgb_values[2]
                        );

                        log::debug!("Trying to write to stream");
                        local_sender.send(command.as_bytes().to_owned()).unwrap();
                        log::debug!("Wrote to stream");
                    }
                }
            }));
        }

        let signal_shutdown_clone = Arc::clone(&self.signal_shutdown);
        let tcp_stream = Arc::clone(&self.tcp_stream);

        self.thread_handles.push(thread::spawn(move || {
            loop {
                // check whether we should shutdown
                let shutdown_result = signal_shutdown_clone.read();
                if shutdown_result.is_ok_and(|v| *v == true) {
                    log::info!("Got shutdown signal, stopping writer thread");
                    break;
                }

                log::info!("Testing");

                while let Ok(data) = receiver.recv_timeout(time::Duration::from_secs(1)) {
                    let mut tcp_stream_lock = tcp_stream.lock().unwrap();
                    tcp_stream_lock.write(data.as_slice()).unwrap();
                }
            }
        }));
    }

    pub fn shutdown_threads(&mut self) {
        {
            let mut shutdown_signal_rwlock = self.signal_shutdown.write().unwrap();
            *shutdown_signal_rwlock = true;
        }

        while let Some(handle) = self.thread_handles.pop() {
            handle.join().unwrap();
        }
    }

    pub fn set_offset(&mut self, offset: (i16, i16)) {
        log::debug!("Set offset to {}, {}", offset.0, offset.1);
        let mut offset_rwlock = self.offset.write().unwrap();
        *offset_rwlock = offset;
    }

    pub fn set_image(&mut self, image: RgbaImage) {
        let mut image_rwlock = self.image.write().unwrap();
        *image_rwlock = image;
    }
}
